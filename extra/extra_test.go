package extra_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"strconv"

	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/extra"
	"hauz.dev/api/extra/errorz"
	"hauz.dev/api/internal/testenv"
)

func TestConv(t *testing.T) {
	for _, n := range []uint64{0, 1, 42, 1 << 63, ^uint64(0)} {
		got, err := extra.ConvStringToUint64(extra.ConvUint64ToString(n))
		if err != nil || got != n {
			t.Errorf("ida e volta de %d = %d, %v", n, got, err)
		}
	}
	for _, s := range []string{"", "abc", "-1", "99999999999999999999999"} {
		if _, err := extra.ConvStringToUint64(s); err == nil {
			t.Errorf("ConvStringToUint64(%q) deveria falhar", s)
		}
	}
}

func TestGetTime(t *testing.T) {
	got, err := time.Parse(time.RFC3339, extra.GetTime())
	if err != nil || time.Since(got) > 5*time.Second || got.Location() != time.UTC {
		t.Fatalf("GetTime = %v, %v", got, err)
	}
}

func TestGenString(t *testing.T) {
	a, err := extra.GenString(40)
	b, _ := extra.GenString(40)
	if err != nil || len(a) != 40 || a == b {
		t.Fatalf("GenString: %q %q %v", a, b, err)
	}
	if strings.Trim(a, "AaBbCcDdEeFfGgHhIiJjKkLlMmNnOoPpQqRrSsTtUuVvWwXxYyZz0123456789") != "" {
		t.Errorf("caractere fora do alfabeto: %q", a)
	}
	if s, err := extra.GenString(0); err != nil || s != "" {
		t.Errorf("GenString(0) = %q, %v", s, err)
	}
}

func TestSnowflake(t *testing.T) {
	seen := map[uint64]bool{}
	var last uint64
	for range 1000 {
		id := extra.NextSnowflake()
		if id <= last || seen[id] {
			t.Fatalf("id %d não é crescente/único", id)
		}
		seen[id], last = true, id
	}
}

func TestValidateUsername(t *testing.T) {
	for name, want := range map[string]bool{
		"abc": true, "A_b_9": true, strings.Repeat("a", 30): true,
		"ab": false, strings.Repeat("a", 31): false, "com espaço": false, "a-b": false, "": false, "~excluida": false,
	} {
		if got := extra.ValidateUsername(name); got != want {
			t.Errorf("ValidateUsername(%q) = %v", name, got)
		}
	}
}

func TestValidateCommunityName(t *testing.T) {
	for name, want := range map[string]bool{"go": true, "Golang1": true, "a": false, "a_b": false, "a b": false, strings.Repeat("a", 31): false} {
		if got := extra.ValidateCommunityName(name); got != want {
			t.Errorf("ValidateCommunityName(%q) = %v", name, got)
		}
	}
}

func TestBlockedNames(t *testing.T) {
	for _, name := range []string{"admin", " ADMIN ", "hauz", "hauzinho", "meuhauz", "gui", "api"} {
		if !extra.IsUsernameBlocked(name) {
			t.Errorf("username %q deveria ser bloqueado", name)
		}
	}
	for _, name := range []string{"carlos", "a_hauz_b", "guilherme"} {
		if extra.IsUsernameBlocked(name) {
			t.Errorf("username %q não deveria ser bloqueado", name)
		}
	}
	for _, name := range []string{"search", "Search", "xhauzx", "admin"} {
		if !extra.IsCommunityNameBlocked(name) {
			t.Errorf("comunidade %q deveria ser bloqueada", name)
		}
	}
	if extra.IsCommunityNameBlocked("golang") {
		t.Error("golang não deveria ser bloqueado")
	}
}

func TestPasswordHashAndVerify(t *testing.T) {
	hash, err := extra.PasswordHash("uma senha")
	if err != nil || !strings.HasPrefix(hash, "$argon2id$v=19$m=83968,t=5,p=3$") {
		t.Fatalf("hash = %q, %v", hash, err)
	}
	if ok, err := extra.PasswordVerify("uma senha", hash); !ok || err != nil {
		t.Errorf("senha correta recusada: %v", err)
	}
	if ok, err := extra.PasswordVerify("outra", hash); ok || err != nil {
		t.Errorf("senha errada: ok=%v err=%v", ok, err)
	}
}

func TestPasswordVerifyRejectsBadHashes(t *testing.T) {
	salt := base64.RawStdEncoding.EncodeToString(make([]byte, 16))
	sum := base64.RawStdEncoding.EncodeToString(make([]byte, 32))
	join := func(v, p, s, h string) string { return "$argon2id$" + v + "$" + p + "$" + s + "$" + h }
	const v, p = "v=19", "m=64,t=1,p=1"
	for name, hash := range map[string]string{
		"vazio":             "",
		"partes a menos":    "$argon2id$v=19",
		"versão ilegível":   join("x", p, salt, sum),
		"versão antiga":     join("v=16", p, salt, sum),
		"parâmetros ruins":  join(v, "m=a", salt, sum),
		"memória enorme":    join(v, "m=999999999,t=1,p=1", salt, sum),
		"memória pequena":   join(v, "m=1,t=1,p=1", salt, sum),
		"zero iterações":    join(v, "m=64,t=0,p=1", salt, sum),
		"muitas iterações":  join(v, "m=64,t=11,p=1", salt, sum),
		"zero paralelismo":  join(v, "m=64,t=1,p=0", salt, sum),
		"muito paralelismo": join(v, "m=128,t=1,p=9", salt, sum),
		"salt inválido":     join(v, p, "!!!", sum),
		"hash inválido":     join(v, p, salt, "!!!"),
		"salt curto":        join(v, p, "YWI", sum),
		"hash curto":        join(v, p, salt, "YWI"),
	} {
		if ok, err := extra.PasswordVerify("x", hash); ok || err == nil {
			t.Errorf("%s: ok=%v err=%v", name, ok, err)
		}
	}
}

func TestPasswordGetEntropy(t *testing.T) {
	if !extra.PasswordGetEntropy(testenv.Password, "a@b.com") {
		t.Error("senha forte recusada")
	}
	for _, weak := range []string{"", "123456", "senha123", "aaaaaaaaaaaaaaaaaaaaaaaa", "password1234"} {
		if extra.PasswordGetEntropy(weak, "a@b.com") {
			t.Errorf("senha fraca aceita: %q", weak)
		}
	}
}

func TestSha256(t *testing.T) {
	if got := extra.Sha256("abc"); got != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("Sha256 = %s", got)
	}
}

func TestSessionTokenRoundTrip(t *testing.T) {
	s, err := extra.ParseSessionToken(extra.GetSessionToken(7, 9, "abc.def segredo"))
	if err != nil || s == nil || *s.UserId != 7 || s.Id != 9 || s.Token != "abc.def segredo" || s.Type != extra.SessionTokenTypeUser {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestParseSessionTokenInvalid(t *testing.T) {
	enc := func(v string) string { return base64.RawStdEncoding.EncodeToString([]byte(v)) }
	// Formato desconhecido: sem erro e sem sessão.
	for _, tok := range []string{"", "semespaco", "a b c", "Bot x.y.z", "User x.y"} {
		if s, err := extra.ParseSessionToken(tok); s != nil || err != nil {
			t.Errorf("%q: %+v %v", tok, s, err)
		}
	}
	// Formato certo com conteúdo inválido: erro.
	for _, tok := range []string{
		"User !!!." + enc("1") + "." + enc("x"),
		"User " + enc("1") + ".!!!." + enc("x"),
		"User " + enc("1") + "." + enc("1") + ".!!!",
		"User " + enc("a") + "." + enc("1") + "." + enc("x"),
		"User " + enc("1") + "." + enc("a") + "." + enc("x"),
	} {
		if s, err := extra.ParseSessionToken(tok); s != nil || err == nil {
			t.Errorf("%q: %+v %v", tok, s, err)
		}
	}
}

func TestSessionByCtx(t *testing.T) {
	ctx := func(cookie string) *gin.Context {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
		if cookie != "" {
			c.Request.AddCookie(&http.Cookie{Name: "token", Value: url.QueryEscape(cookie)})
		}
		return c
	}
	if s, err := extra.SessionByCtx(ctx("")); s != nil || err != nil {
		t.Errorf("sem cookie: %+v %v", s, err)
	}
	if s, err := extra.SessionByCtx(ctx("lixo")); s != nil || err != nil {
		t.Errorf("cookie inválido: %+v %v", s, err)
	}
	if _, err := extra.SessionByCtx(ctx("User !.!.!")); err == nil {
		t.Error("base64 inválido deveria dar erro")
	}
	s, err := extra.SessionByCtx(ctx(extra.GetSessionToken(1, 2, "x")))
	if err != nil || s == nil || s.Id != 2 {
		t.Errorf("cookie válido: %+v %v", s, err)
	}
}

func TestSetupProductionMode(t *testing.T) {
	defer func() { extra.IsProduction = false }()
	for value, want := range map[string]bool{"true": true, "false": false, "": true, "1": true} {
		t.Setenv("PROD", value)
		extra.SetupProductionMode()
		if extra.IsProduction != want {
			t.Errorf("PROD=%q -> %v", value, extra.IsProduction)
		}
	}
}

func TestTOTP(t *testing.T) {
	secret, err := extra.TOTPGenerateSecret()
	if err != nil || len(secret) != 32 {
		t.Fatalf("segredo %q %v", secret, err)
	}
	step := extra.TOTPValidate(secret, testenv.TOTP(secret, 0), 0)
	if step == 0 {
		t.Fatal("código atual recusado")
	}
	if extra.TOTPValidate(secret, testenv.TOTP(secret, 0), step) != 0 {
		t.Error("código reutilizado foi aceito")
	}
	if extra.TOTPValidate(" "+strings.ToLower(secret)+" ", " "+testenv.TOTP(secret, 0)+" ", 0) == 0 {
		t.Error("espaços e minúsculas deveriam ser tolerados")
	}
	if extra.TOTPValidate(secret, testenv.TOTP(secret, -1), 0) == 0 {
		t.Error("um passo atrás deveria ser aceito")
	}
	if extra.TOTPValidate(secret, testenv.TOTP(secret, 5), 0) != 0 {
		t.Error("código distante aceito")
	}
	for _, code := range []string{"", "12345", "1234567"} {
		if extra.TOTPValidate(secret, code, 0) != 0 {
			t.Errorf("código %q aceito", code)
		}
	}
	if extra.TOTPValidate("não é base32!", "123456", 0) != 0 {
		t.Error("segredo inválido aceito")
	}
}

// O link precisa ser lido por aplicativos autenticadores.
func TestTOTPURL(t *testing.T) {
	u, err := url.Parse(extra.TOTPURL("ABC", "a b@x.com"))
	if err != nil || u.Scheme != "otpauth" || u.Host != "totp" || u.Path != "/Hauz:a b@x.com" {
		t.Fatalf("%v %v", u, err)
	}
	q := u.Query()
	if q.Get("secret") != "ABC" || q.Get("issuer") != "Hauz" || q.Get("digits") != "6" || q.Get("period") != "30" {
		t.Fatalf("query %v", q)
	}
}

func TestCaptchaDisabled(t *testing.T) {
	t.Setenv("TURNSTILE_SECRET_KEY", "")
	if extra.CaptchaEnabled() || !extra.CaptchaVerify("", "") {
		t.Fatal("sem segredo o captcha fica desativado")
	}
}

func TestCaptchaVerify(t *testing.T) {
	t.Setenv("TURNSTILE_SECRET_KEY", "segredo")
	if !extra.CaptchaEnabled() {
		t.Fatal("deveria estar ativado")
	}
	// Sem stub, a chamada externa falha.
	if extra.CaptchaVerify("tok", "1.2.3.4") {
		t.Error("falha de rede deveria recusar")
	}
	testenv.StubHTTP(t, func(r *http.Request) (int, string) {
		r.ParseForm()
		if r.URL.Host != "challenges.cloudflare.com" || r.PostForm.Get("secret") != "segredo" || r.PostForm.Get("remoteip") != "1.2.3.4" {
			t.Errorf("requisição inesperada: %s %v", r.URL, r.PostForm)
		}
		switch r.PostForm.Get("response") {
		case "bom":
			return 200, `{"success":true}`
		case "lixo":
			return 200, `<html>`
		}
		return 200, `{"success":false}`
	})
	for tok, want := range map[string]bool{"bom": true, " bom ": true, "ruim": false, "lixo": false, "": false, strings.Repeat("a", 2049): false} {
		if got := extra.CaptchaVerify(tok, "1.2.3.4"); got != want {
			t.Errorf("token %.10q = %v", tok, got)
		}
	}
}

func TestRedis(t *testing.T) {
	testenv.FlushRedis(t)
	if extra.Redis() != extra.Redis() {
		t.Error("o cliente deveria ser compartilhado")
	}
	if err := extra.Redis().Ping(context.Background()).Err(); err != nil {
		t.Fatal(err)
	}
}

func TestTypedTxErr(t *testing.T) {
	var err error = &errorz.TypedTxErr{Status: 400, Code: 5}
	var target *errorz.TypedTxErr
	if !errors.As(err, &target) || target.Code != 5 || err.Error() == "" {
		t.Fatal("TypedTxErr")
	}
}

func TestIntegrityVerify(t *testing.T) {
	t.Setenv("PLAY_INTEGRITY_PACKAGE", "")
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, _ := x509.MarshalPKCS8PrivateKey(key)
	pemKey := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	creds, _ := json.Marshal(map[string]string{"client_email": "svc@x.iam", "private_key": pemKey})
	t.Setenv("PLAY_INTEGRITY_CREDENTIALS", "")
	was := extra.IsProduction
	t.Cleanup(func() { extra.IsProduction = was })
	extra.IsProduction = true
	if extra.IntegrityEnabled() || extra.IntegrityVerify("tok", "req") {
		t.Fatal("em produção, sem credenciais, recusa")
	}
	extra.IsProduction = false
	if !extra.IntegrityVerify("", "req") {
		t.Fatal("fora de produção a verificação fica desativada")
	}
	extra.IsProduction = true
	t.Setenv("PLAY_INTEGRITY_CREDENTIALS", string(creds))
	if !extra.IntegrityEnabled() {
		t.Fatal("deveria estar ativado")
	}
	verdict := func(pkg, nonce, app string, device []string, age time.Duration) string {
		out, _ := json.Marshal(map[string]any{"tokenPayloadExternal": map[string]any{
			"requestDetails":  map[string]string{"requestPackageName": pkg, "nonce": nonce, "timestampMillis": strconv.FormatInt(time.Now().Add(-age).UnixMilli(), 10)},
			"appIntegrity":    map[string]string{"appRecognitionVerdict": app, "packageName": pkg},
			"deviceIntegrity": map[string]any{"deviceRecognitionVerdict": device},
		}})
		return string(out)
	}
	good := []string{"MEETS_DEVICE_INTEGRITY"}
	nonce := extra.IntegrityNonce("req1")
	answers := map[string]string{
		"bom":      verdict("dev.hauz.mobile", nonce, "PLAY_RECOGNIZED", good, 0),
		"outro":    verdict("dev.hauz.mobile", extra.IntegrityNonce("req2"), "PLAY_RECOGNIZED", good, 0),
		"pacote":   verdict("com.falso", nonce, "PLAY_RECOGNIZED", good, 0),
		"velho":    verdict("dev.hauz.mobile", nonce, "PLAY_RECOGNIZED", good, time.Hour),
		"app":      verdict("dev.hauz.mobile", nonce, "UNRECOGNIZED_VERSION", good, 0),
		"aparelho": verdict("dev.hauz.mobile", nonce, "PLAY_RECOGNIZED", []string{}, 0),
	}
	testenv.StubHTTP(t, func(r *http.Request) (int, string) {
		if r.URL.Host == "oauth2.googleapis.com" {
			return 200, `{"access_token":"acesso","expires_in":3600}`
		}
		if !strings.HasSuffix(r.URL.Path, "/dev.hauz.mobile:decodeIntegrityToken") || r.Header.Get("Authorization") != "Bearer acesso" {
			t.Errorf("requisição inesperada: %s", r.URL)
		}
		var body struct {
			Token string `json:"integrity_token"`
		}
		json.NewDecoder(r.Body).Decode(&body)
		if answer, ok := answers[body.Token]; ok {
			return 200, answer
		}
		return 400, `{}`
	})
	for tok, want := range map[string]bool{"bom": true, "outro": false, "pacote": false, "velho": false, "app": false, "aparelho": false, "desconhecido": false, "": false} {
		if got := extra.IntegrityVerify(tok, "req1"); got != want {
			t.Errorf("token %q = %v", tok, got)
		}
	}
}
