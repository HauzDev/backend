package ratelimit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/extra"
	"hauz.dev/api/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m, "ratelimit", 2) }

func TestLimitConstructors(t *testing.T) {
	if PerMinute(1) != (Limit{1, time.Minute}) || PerHour(2) != (Limit{2, time.Hour}) || PerDay(3) != (Limit{3, 24 * time.Hour}) {
		t.Fatal("construtores")
	}
}

func TestWindowKeysAndExpiry(t *testing.T) {
	c := check{key: "r:x|ip:::1", limit: 1, window: 60000}
	curr, prev := windowKeys(c, 120000)
	if curr != "rl:r:x|ip:::1:60:2" || prev != "rl:r:x|ip:::1:60:1" {
		t.Fatalf("%s %s", curr, prev)
	}
	if expiredKey(curr, 120000) || expiredKey(prev, 120000) {
		t.Error("janela atual e anterior não expiraram")
	}
	if !expiredKey(curr, 240000) {
		t.Error("duas janelas depois deveria expirar")
	}
	for _, bad := range []string{"", "x", "a:b", "rl:a:x:1", "rl:a:60:x", "rl:a:0:1"} {
		if !expiredKey(bad, 0) {
			t.Errorf("chave malformada %q deveria ser descartada", bad)
		}
	}
}

func TestRetryAfter(t *testing.T) {
	c := check{limit: 10, window: 1000}
	// Janela atual cheia: só na próxima.
	if got := retryAfter(250, c, 10, 0); got <= 750*time.Millisecond || got > time.Second {
		t.Errorf("cheia: %v", got)
	}
	// Peso da janela anterior ainda grande: espera dentro desta janela.
	if got := retryAfter(0, c, 0, 20); got <= 0 || got >= time.Second {
		t.Errorf("anterior: %v", got)
	}
	if got := retryAfter(0, c, 0, 0); got != time.Millisecond {
		t.Errorf("mínimo: %v", got)
	}
}

func testAllow(t *testing.T, allow func(now int64, checks []check) result) {
	const win = int64(1000)
	a := []check{{key: "a", limit: 3, window: win}}
	for i := range 3 {
		if allow(10_000, a).blocked {
			t.Fatalf("bloqueado na %dª", i+1)
		}
	}
	res := allow(10_000, a)
	if !res.blocked || res.retry <= 0 {
		t.Fatalf("a 4ª deveria bloquear: %+v", res)
	}
	// Janela deslizante: no começo da próxima a anterior ainda pesa.
	if !allow(11_000, a).blocked {
		t.Error("não pode haver rajada na virada da janela")
	}
	if allow(11_900, a).blocked {
		t.Error("perto do fim da janela seguinte deveria liberar")
	}
	// Um limite estourado não gasta a cota dos outros.
	both := []check{{key: "b", limit: 5, window: win}, {key: "c", limit: 1, window: win}}
	allow(20_000, both)
	for range 10 {
		allow(20_000, both)
	}
	only := []check{{key: "b", limit: 5, window: win}}
	for i := range 4 {
		if allow(20_000, only).blocked {
			t.Fatalf("cota de b foi gasta por requisições bloqueadas (%d)", i)
		}
	}
}

func TestAllowMemory(t *testing.T) {
	m := &memStore{counts: map[string]int64{}}
	testAllow(t, m.allow)
}

func TestAllowRedis(t *testing.T) {
	testenv.FlushRedis(t)
	testAllow(t, func(now int64, checks []check) result {
		res, err := allowRedis(now, checks)
		if err != nil {
			t.Fatal(err)
		}
		return res
	})
}

func TestAllowWithoutChecks(t *testing.T) {
	if allow(nil).blocked {
		t.Fatal("sem limites nada bloqueia")
	}
}

func TestAllowFallsBackToMemory(t *testing.T) {
	testenv.FlushRedis(t)
	defer redisDownUntil.Store(0)
	// Um valor de tipo errado faz o script falhar, como um Redis com problema.
	now := time.Now().UnixMilli()
	c := check{key: "quebrado", limit: 2, window: int64(time.Hour / time.Millisecond)}
	curr, _ := windowKeys(c, now)
	if err := extra.Redis().LPush(context.Background(), curr, "x").Err(); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)
	lastRedisLog = time.Time{}
	for range 2 {
		if allow([]check{c}).blocked {
			t.Fatal("o fallback deveria liberar")
		}
	}
	if !allow([]check{c}).blocked {
		t.Fatal("o fallback em memória também limita")
	}
	if redisDownUntil.Load() <= now {
		t.Error("deveria entrar em espera antes de tentar o Redis de novo")
	}
	logRedisFailure(errors.New("de novo"))
	if n := strings.Count(buf.String(), "sem Redis"); n != 1 {
		t.Errorf("log repetido %d vezes", n)
	}
}

// ---------- Middleware ----------

func router(t *testing.T, cfg Config) func(method, path, ip, cookie string) *httptest.ResponseRecorder {
	t.Helper()
	testenv.FlushRedis(t)
	redisDownUntil.Store(0)
	t.Setenv("RATELIMIT_DISABLED", "")
	r := gin.New()
	g := r.Group("/v1")
	g.Use(Middleware(cfg))
	ok := func(c *gin.Context) { c.Status(204) }
	g.GET("/a", ok)
	g.POST("/a", ok)
	g.GET("/a/b", ok)
	g.GET("/ab", ok)
	g.POST("/hook/:id", ok)
	return func(method, path, ip, cookie string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.RemoteAddr = ip + ":1234"
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: "token", Value: cookie})
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
}

func one(n int64) []Limit { return []Limit{PerHour(n)} }

func TestMiddlewareRouteLimitAndResponse(t *testing.T) {
	do := router(t, Config{Prefix: "/v1", Routes: map[string]Rule{"GET /a": {Limits: one(2)}}, DefaultRead: Rule{Limits: one(100)}})
	for range 2 {
		if w := do("GET", "/v1/a", "1.1.1.1", ""); w.Code != 204 {
			t.Fatalf("status %d", w.Code)
		}
	}
	w := do("GET", "/v1/a", "1.1.1.1", "")
	var body struct {
		Code      int    `json:"code"`
		EndAt     int64  `json:"end_at"`
		Timestamp string `json:"timestamp"`
	}
	json.Unmarshal(w.Body.Bytes(), &body)
	retry, _ := strconv.Atoi(w.Header().Get("Retry-After"))
	if w.Code != 429 || body.Code != 4 || body.EndAt <= time.Now().UnixMilli() || retry < 1 || body.Timestamp == "" {
		t.Fatalf("%d %s Retry-After=%d", w.Code, w.Body, retry)
	}
	if do("GET", "/v1/a", "2.2.2.2", "").Code != 204 {
		t.Error("outro IP tem cota própria")
	}
	if do("GET", "/v1/naoexiste", "1.1.1.1", "").Code != 404 {
		t.Error("rota inexistente responde 404")
	}
}

func TestMiddlewareDefaultsGroupsAndGlobal(t *testing.T) {
	do := router(t, Config{Prefix: "/v1", DefaultRead: Rule{Limits: one(100)}, DefaultWrite: Rule{Limits: one(1)},
		Groups: map[string][]Limit{"/a": one(2)}})
	if do("POST", "/v1/a", "1.1.1.1", "").Code != 204 || do("POST", "/v1/a", "1.1.1.1", "").Code != 429 {
		t.Error("padrão de escrita")
	}
	// O grupo /a soma /a e /a/b, mas não /ab. Já houve 1 POST /a.
	if do("GET", "/v1/a/b", "1.1.1.1", "").Code != 204 || do("GET", "/v1/a", "1.1.1.1", "").Code != 429 {
		t.Error("limite de grupo")
	}
	if do("GET", "/v1/ab", "1.1.1.1", "").Code != 204 {
		t.Error("/ab não faz parte do grupo /a")
	}

	do = router(t, Config{Prefix: "/v1", DefaultRead: Rule{Limits: one(100)}, GlobalIP: one(2)})
	do("GET", "/v1/a", "1.1.1.1", "")
	do("GET", "/v1/ab", "1.1.1.1", "")
	if do("GET", "/v1/a/b", "1.1.1.1", "").Code != 429 {
		t.Error("limite global por IP")
	}
}

func TestMiddlewareSessionKeys(t *testing.T) {
	do := router(t, Config{Prefix: "/v1", IPMultiplier: 2, DefaultRead: Rule{Limits: one(1)}, GlobalSession: one(100)})
	if do("GET", "/v1/a", "1.1.1.1", "s1").Code != 204 || do("GET", "/v1/a", "1.1.1.1", "s1").Code != 429 {
		t.Fatal("limite por sessão")
	}
	if do("GET", "/v1/a", "1.1.1.1", "s2").Code != 204 {
		t.Error("outra sessão no mesmo IP usa a folga")
	}
	// IP: limite 1 * multiplicador 2, então um cookie forjado não dá cota nova.
	if do("GET", "/v1/a", "1.1.1.1", "s3").Code != 429 {
		t.Error("o limite por IP precisa valer mesmo trocando de cookie")
	}
	// Cookie gigante é ignorado (conta como sem sessão).
	do = router(t, Config{Prefix: "/v1", DefaultRead: Rule{Limits: one(1)}})
	do("GET", "/v1/a", "3.3.3.3", strings.Repeat("x", 600))
	if do("GET", "/v1/a", "3.3.3.3", "").Code != 429 {
		t.Error("cookie grande demais deveria contar pelo IP")
	}
}

func TestMiddlewareKeyIPKeyParamBucketExempt(t *testing.T) {
	do := router(t, Config{Prefix: "/v1", GlobalIP: one(3), Routes: map[string]Rule{
		"GET /a":         {Limits: one(1), Key: KeyIP, Bucket: "comum"},
		"POST /a":        {Limits: one(1), Key: KeyIP, Bucket: "comum"},
		"POST /hook/:id": {Limits: one(1), Key: KeyParam, Param: "id", Exempt: true},
	}})
	do("GET", "/v1/a", "1.1.1.1", "s1")
	if do("GET", "/v1/a", "1.1.1.1", "s2").Code != 429 {
		t.Error("KeyIP ignora a sessão")
	}
	if do("POST", "/v1/a", "1.1.1.1", "").Code != 429 {
		t.Error("bucket compartilhado entre rotas")
	}
	if do("POST", "/v1/hook/1", "1.1.1.1", "").Code != 204 || do("POST", "/v1/hook/1", "2.2.2.2", "").Code != 429 {
		t.Error("KeyParam conta pelo parâmetro")
	}
	// Isento dos globais: várias integrações passam do limite global por IP.
	for i := 2; i < 8; i++ {
		if do("POST", "/v1/hook/"+strconv.Itoa(i), "1.1.1.1", "").Code != 204 {
			t.Fatalf("rota isenta limitada em %d", i)
		}
	}
}

func TestMiddlewareDisabled(t *testing.T) {
	t.Setenv("RATELIMIT_DISABLED", "true")
	r := gin.New()
	r.Use(Middleware(Config{DefaultRead: Rule{Limits: one(0)}}))
	r.GET("/a", func(c *gin.Context) { c.Status(204) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/a", nil))
	if w.Code != 204 {
		t.Fatal(w.Code)
	}
}

func TestAudit(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)
	Audit(Config{Prefix: "/v1", Routes: map[string]Rule{"GET /tem": {}, "GET /sumiu": {}}}, gin.RoutesInfo{
		{Method: "GET", Path: "/v1/tem"}, {Method: "GET", Path: "/v1/sem"}, {Method: "GET", Path: "/fora"},
	})
	out := buf.String()
	if !strings.Contains(out, "padrão em GET /sem") || !strings.Contains(out, "inexistente: GET /sumiu") || strings.Contains(out, "/fora") || strings.Contains(out, "GET /tem") {
		t.Fatal(out)
	}
}

func TestMiddlewareKeyParamIPAndIPLimits(t *testing.T) {
	do := router(t, Config{Prefix: "/v1", Routes: map[string]Rule{
		"POST /hook/:id": {Limits: one(1), Key: KeyParamIP, Param: "id", Exempt: true, IPLimits: one(2)},
	}})
	want := func(path, ip string, status int) {
		t.Helper()
		if got := do("POST", path, ip, "").Code; got != status {
			t.Error(path, ip, got, "esperado", status)
		}
	}
	want("/v1/hook/1", "1.1.1.1", 204)
	want("/v1/hook/1", "1.1.1.1", 429)
	// Outro IP não é afetado pela cota gasta no mesmo parâmetro.
	want("/v1/hook/1", "2.2.2.2", 204)
	// Trocar o parâmetro não passa do limite por IP.
	want("/v1/hook/2", "1.1.1.1", 204)
	want("/v1/hook/3", "1.1.1.1", 429)
}

func TestMiddlewareFrontSecret(t *testing.T) {
	secret := strings.Repeat("s", minFrontSecret)
	t.Setenv("FRONT_SECRET", secret)
	t.Setenv("RATELIMIT_DISABLED", "")
	gin.SetMode(gin.TestMode)
	r := gin.New()
	rule := Rule{Limits: one(0), Key: KeyIP}
	r.Use(Middleware(Config{DefaultRead: rule, DefaultWrite: rule, Front: map[string]bool{"GET /a": true, "POST /a": true}}))
	ok := func(c *gin.Context) { c.Status(204) }
	r.GET("/a", ok)
	r.GET("/b", ok)
	r.POST("/a", ok)
	for _, tc := range []struct {
		method, path, header string
		want                 int
	}{
		{"GET", "/a", secret, 204},
		{"GET", "/a", "errado", 429},
		{"GET", "/a", "", 429},
		{"GET", "/b", secret, 429},
		{"POST", "/a", secret, 429},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set(FrontHeader, tc.header)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Error(tc.method, tc.path, w.Code, "esperado", tc.want)
		}
	}
}
