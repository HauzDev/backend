package routes_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/internal/testenv"
	"hauz.dev/api/routes/shared"
)

func sessionCookie(res response) string {
	for _, c := range res.Cookies {
		if c.Name == "token" && c.MaxAge > 0 {
			v, _ := url.QueryUnescape(c.Value)
			return v
		}
	}
	return ""
}

func TestRegister(t *testing.T) {
	e := setup(t)
	invite := testenv.NewInvite(t, e.db, nil, nil)
	body := func(email, password, code string, terms bool) M {
		return M{"email": email, "password": password, "terms_accepted": terms, "invite_code": code}
	}
	const path = "/user/account/register"
	e.want(400, 5, "POST", path, "", "{")
	e.want(400, 5, "POST", path, "", body("sem-arroba", testenv.Password, invite.Code, true))
	e.want(400, 5, "POST", path, "", body("a@teste.dev", testenv.Password, invite.Code, false))
	e.want(400, 1001, "POST", path, "", body("a@teste.dev", "123456", invite.Code, true))
	e.want(400, 1003, "POST", path, "", body("a@teste.dev", testenv.Password, "nao-existe", true))
	res := e.want(201, 0, "POST", path, "", body("Nova@Teste.dev", testenv.Password, invite.Code, true))
	if res.Str("message_code") != "CHECK_MAIL" {
		t.Error(res.Obj())
	}
	var user tables.User
	e.ok(e.db.First(&user, "email = ?", "nova@teste.dev").Error)
	if user.Password == testenv.Password || !strings.HasPrefix(user.Password, "$argon2id$") || user.EmailVerified {
		t.Errorf("%+v", user)
	}
	other := testenv.NewInvite(t, e.db, nil, nil)
	e.want(400, 1002, "POST", path, "", body("nova@teste.dev", testenv.Password, other.Code, true))
	e.want(400, 1003, "POST", path, "", body("outra@teste.dev", testenv.Password, invite.Code, true))
}

func TestLogin(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	const path = "/user/account/login"
	login := func(email, password, invite string) response {
		return e.do("POST", path, "", M{"email": email, "password": password, "invite_code": invite})
	}
	e.want(400, 5, "POST", path, "", M{"email": "x@y.com"})
	e.check(login("ninguem@teste.dev", testenv.Password, ""), 401, 1001, "conta inexistente")
	e.check(login(a.User.Email, "errada", ""), 401, 1001, "senha errada")

	res := login("  ANA@teste.dev ", testenv.Password, "")
	e.check(res, 201, 0, "login")
	token := sessionCookie(res)
	if token == "" {
		t.Fatal("sem cookie")
	}
	for _, c := range res.Cookies {
		if c.Name == "token" && (!c.HttpOnly || c.SameSite != http.SameSiteLaxMode) {
			t.Errorf("cookie inseguro: %+v", c)
		}
	}
	e.want(200, 0, "GET", "/user/profile", token, nil)

	e.db.Model(&a.User).Update("email_verified", false)
	e.check(login(a.User.Email, testenv.Password, ""), 401, 1002, "e-mail não verificado")
	e.db.Model(&a.User).Update("email_verified", true)

	e.db.Delete(&tables.Invite{}, "used_by_id = ?", a.User.ID)
	e.check(login(a.User.Email, testenv.Password, ""), 401, 1003, "sem convite")
	e.check(login(a.User.Email, testenv.Password, "ruim"), 401, 1004, "convite inválido")
	invite := testenv.NewInvite(t, e.db, nil, nil)
	e.check(login(a.User.Email, testenv.Password, invite.Code), 201, 0, "com convite")

	e.ok(e.db.Omit("User", "Punisher").Create(&tables.UserPunishment{UserID: a.User.ID, PunishedBy: db_enums.DeletedUserID, Type: db_enums.PunishmentBan}).Error)
	e.check(login(a.User.Email, testenv.Password, ""), 403, 15, "banida")
}

func TestEmailVerificationDisabled(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	e.db.Model(&a.User).Update("email_verified", false)
	body := M{"email": a.User.Email, "password": testenv.Password}
	e.check(e.do("POST", "/user/account/login", "", body), 401, 1002, "ligada por padrão")

	t.Setenv("EMAIL_VERIFICATION_REQUIRED", "false")
	e.check(e.do("POST", "/user/account/login", "", body), 201, 0, "desligada")
	invite := testenv.NewInvite(t, e.db, nil, nil)
	res := e.want(201, 0, "POST", "/user/account/register", "", M{"email": "novo@teste.dev", "password": testenv.Password, "terms_accepted": true, "invite_code": invite.Code})
	if res.Str("message_code") != "ACCOUNT_CREATED" {
		t.Error(string(res.Raw))
	}
}

func TestLoginWithCaptcha(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	t.Setenv("TURNSTILE_SECRET_KEY", "segredo")
	testenv.StubHTTP(t, func(r *http.Request) (int, string) {
		r.ParseForm()
		if r.PostForm.Get("response") == "bom" {
			return 200, `{"success":true}`
		}
		return 200, `{"success":false}`
	})
	login := func() string {
		res := e.want(403, 2, "POST", "/user/account/login", "", M{"email": a.User.Email, "password": testenv.Password})
		id := res.Str("req_id")
		if id == "" {
			t.Fatal("sem req_id")
		}
		return id
	}
	const path = "/captcha/verify"
	e.want(400, 5, "POST", path, "", M{})
	e.want(400, 1001, "POST", path, "", M{"req_id": "nada", "token": "bom"})
	id := login()
	e.want(400, 1002, "POST", path, "", M{"req_id": id, "token": "ruim"})
	res := e.want(201, 0, "POST", path, "", M{"req_id": id, "token": "bom"})
	if sessionCookie(res) == "" {
		t.Error("sem cookie")
	}
	e.want(400, 1001, "POST", path, "", M{"req_id": id, "token": "bom"}) // uso único

	id = login()
	for range 5 {
		e.want(400, 1002, "POST", path, "", M{"req_id": id, "token": "ruim"})
	}
	e.want(400, 1001, "POST", path, "", M{"req_id": id, "token": "bom"}) // descartado após 5 erros
}

func TestLoginWithOTP(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	secret := "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
	e.db.Model(&a.User).Updates(M{"otp_secret": secret, "otp_enabled": true})
	res := e.want(403, 3, "POST", "/user/account/login", "", M{"email": a.User.Email, "password": testenv.Password})
	if str(field(res.JSON, "options.0")) != "otp" {
		t.Fatal(res.Obj())
	}
	id := res.Str("req_id")
	const path = "/user/me/otp/verify"
	e.want(400, 5, "POST", path, "", M{"req_id": id})
	e.want(400, 1001, "POST", path, "", M{"req_id": "nada", "code": "000000"})
	e.want(401, 1002, "POST", path, "", M{"req_id": id, "code": "abcdef"})
	code := testenv.TOTP(secret, 0)
	ok := e.want(201, 0, "POST", path, "", M{"req_id": id, "code": code})
	if sessionCookie(ok) == "" {
		t.Error("sem cookie")
	}
	// O mesmo código não vale para outro login.
	res = e.want(403, 3, "POST", "/user/account/login", "", M{"email": a.User.Email, "password": testenv.Password})
	e.want(401, 1002, "POST", path, "", M{"req_id": res.Str("req_id"), "code": code})
}

func TestPasskeys(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	auth := newAuthenticator(t)

	e.want(401, 1, "POST", "/user/me/passkeys", "", M{"password": testenv.Password})
	e.want(401, 1, "GET", "/user/me/passkeys", "", nil)
	// Sem segundo fator, as opções vêm direto.
	e.want(400, 5, "POST", "/user/me/passkeys", a.Token, nil)
	e.want(401, 1005, "POST", "/user/me/passkeys", a.Token, M{"password": "errada"})
	begin := e.want(200, 0, "POST", "/user/me/passkeys", a.Token, M{"password": testenv.Password})
	id, options := begin.Str("req_id"), begin.Obj()["options"]
	cred := auth.register(options)
	e.want(400, 1003, "POST", "/user/me/passkeys", a.Token, M{"req_id": id, "name": strings.Repeat("x", 51), "credential": cred})
	e.want(400, 1001, "POST", "/user/me/passkeys", b.Token, M{"req_id": id, "credential": cred}) // de outra conta
	e.want(400, 1001, "POST", "/user/me/passkeys", a.Token, M{"req_id": "nada", "credential": cred})
	e.want(400, 1002, "POST", "/user/me/passkeys", a.Token, M{"req_id": id, "credential": M{"id": "x"}})
	created := e.want(201, 0, "POST", "/user/me/passkeys", a.Token, M{"req_id": id, "name": " Notebook ", "credential": cred})
	passkeyID := str(created.Obj()["id"])
	if created.Str("name") != "Notebook" {
		t.Error(created.Obj())
	}
	e.want(400, 1001, "POST", "/user/me/passkeys", a.Token, M{"req_id": id, "credential": cred})

	list := e.want(200, 0, "GET", "/user/me/passkeys", a.Token, nil)
	if len(list.List()) != 1 || str(field(list.JSON, "0.name")) != "Notebook" {
		t.Fatal(string(list.Raw))
	}

	// Login sem senha.
	start := e.want(200, 0, "POST", "/user/account/login/passkey/begin", "", nil)
	reqID := start.Str("req_id")
	const finish = "/user/account/login/passkey/finish"
	e.want(400, 5, "POST", finish, "", M{"req_id": reqID})
	e.want(400, 1001, "POST", finish, "", M{"req_id": "nada", "credential": M{}})
	e.want(400, 1002, "POST", finish, "", M{"req_id": reqID, "credential": M{"id": "x"}})
	stranger := newAuthenticator(t)
	stranger.handle = auth.handle
	e.want(401, 1002, "POST", finish, "", M{"req_id": reqID, "credential": stranger.assert(start.Obj()["options"])})
	res := e.want(201, 0, "POST", finish, "", M{"req_id": reqID, "credential": auth.assert(start.Obj()["options"])})
	passkeyToken := sessionCookie(res)
	if passkeyToken == "" {
		t.Fatal("sem cookie")
	}
	e.want(400, 1001, "POST", finish, "", M{"req_id": reqID, "credential": auth.assert(start.Obj()["options"])})
	list = e.want(200, 0, "GET", "/user/me/passkeys", a.Token, nil)
	if field(list.JSON, "0.sessions.0.id") == nil || field(list.JSON, "0.last_used_at") == nil {
		t.Error(string(list.Raw))
	}

	// Com passkey cadastrada, o login por senha pede o segundo fator.
	login := e.want(403, 3, "POST", "/user/account/login", "", M{"email": a.User.Email, "password": testenv.Password})
	const verify = "/user/me/passkey/verify"
	e.want(400, 5, "POST", verify, "", M{})
	e.want(400, 1001, "POST", verify, "", M{"req_id": "nada", "credential": M{}})
	e.want(400, 1002, "POST", verify, "", M{"req_id": login.Str("req_id"), "credential": M{"id": "x"}})
	e.want(401, 1002, "POST", verify, "", M{"req_id": login.Str("req_id"), "credential": stranger.assert(login.Obj()["passkey_options"])})
	res = e.want(201, 0, "POST", verify, "", M{"req_id": login.Str("req_id"), "credential": auth.assert(login.Obj()["passkey_options"])})
	if sessionCookie(res) == "" {
		t.Error("sem cookie")
	}

	// Remover exige o segundo fator, feito com a própria passkey e com a sessão do dono.
	e.want(401, 1, "DELETE", "/user/me/passkeys/"+passkeyID, "", nil)
	e.want(404, 1001, "DELETE", "/user/me/passkeys/"+passkeyID, b.Token, nil)
	e.want(404, 1001, "DELETE", "/user/me/passkeys/0", a.Token, nil)
	del := e.want(403, 3, "DELETE", "/user/me/passkeys/"+passkeyID, a.Token, nil)
	body := M{"req_id": del.Str("req_id"), "credential": auth.assert(del.Obj()["passkey_options"])}
	e.want(400, 1001, "POST", verify, b.Token, body)
	e.want(204, 0, "POST", verify, a.Token, body)
	if e.count(&tables.Passkey{}, "true") != 0 {
		t.Error("passkey não removida")
	}
	e.want(401, 1, "GET", "/user/profile", passkeyToken, nil) // sessões da passkey caem junto

	// Limite de passkeys.
	for i := range 20 {
		e.ok(e.db.Omit("User").Create(&tables.Passkey{UserID: b.User.ID, CredentialID: []byte{byte(i)}, PublicKey: []byte{1}, CreatedAt: time.Now()}).Error)
	}
	e.want(400, 1004, "POST", "/user/me/passkeys", b.Token, M{"password": testenv.Password})
}

func TestOAuth(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	for _, p := range []string{"GITHUB", "GOOGLE"} {
		t.Setenv("OAUTH_"+p+"_CLIENT_ID", "id")
		t.Setenv("OAUTH_"+p+"_CLIENT_SECRET", "segredo")
		t.Setenv("OAUTH_"+p+"_REDIRECT_URL", "https://localhost/cb")
	}
	previous := shared.SendMail
	notices := make(chan string, 8)
	shared.SendMail = func(to string, _ extra.Email) error { notices <- to; return nil }
	t.Cleanup(func() { shared.SendMail = previous })
	testenv.StubHTTP(t, func(r *http.Request) (int, string) {
		switch r.URL.Host {
		case "github.com", "oauth2.googleapis.com":
			r.ParseForm()
			switch r.PostForm.Get("code") {
			case "recusado":
				return 200, `{}`
			case "semid":
				return 200, `{"access_token":"semid"}`
			case "erro":
				return 200, `{"access_token":"erro"}`
			}
			return 200, `{"access_token":"tok"}`
		case "api.github.com", "openidconnect.googleapis.com":
			switch r.Header.Get("Authorization") {
			case "Bearer semid":
				return 200, `{}`
			case "Bearer erro":
				return 500, `{}`
			}
			return 200, `{"id":123,"sub":"abc"}`
		}
		return 500, ``
	})
	e.want(404, 1001, "GET", "/user/account/facebook/login", "", nil)

	for _, platform := range []string{"github", "google"} {
		path := "/user/account/" + platform + "/login"
		start := e.want(302, 0, "GET", path, "", nil)
		loc, err := url.Parse(start.Header.Get("Location"))
		e.ok(err)
		state := loc.Query().Get("state")
		if state == "" || loc.Query().Get("client_id") != "id" || len(start.Cookies) != 1 {
			t.Fatal(loc)
		}
		callback := func(code, sent, token string) response {
			return e.send("GET", path+"?code="+code+"&state="+sent, token, nil, opts{cookies: []*http.Cookie{{Name: "oauth_state_" + platform, Value: state}}})
		}
		e.check(callback("ok", "outro", ""), 400, 1002, "state errado")
		e.check(e.do("GET", path+"?code=ok&state="+state, "", nil), 400, 1002, "sem cookie")
		for _, code := range []string{"recusado", "semid", "erro"} {
			e.check(callback(code, state, ""), 502, 1003, code)
		}
		e.check(callback("ok", state, ""), 401, 1004, "não vinculada")
		linked := callback("ok", state, a.Token)
		e.check(linked, 200, 0, "vincular")
		if linked.Str("message_code") != "OAUTH_LINKED" {
			t.Error(linked.Obj())
		}
		select {
		case to := <-notices:
			if to != a.User.Email {
				t.Error("aviso para", to)
			}
		case <-time.After(5 * time.Second):
			t.Error("vínculo sem aviso por e-mail")
		}
		e.check(callback("ok", state, a.Token), 200, 0, "vincular de novo")
		e.check(callback("ok", state, b.Token), 409, 1005, "de outra conta")
		login := callback("ok", state, "")
		e.check(login, 201, 0, "login")
		if sessionCookie(login) == "" {
			t.Error("sem cookie")
		}
		// Recuperar a senha remove os logins vinculados.
		e.ok(db_helpers.ResetUserPassword(a.User.ID, a.User.Password, e.db))
		e.check(callback("ok", state, ""), 401, 1004, "vínculo removido")
		_, a.Token = testenv.NewSession(t, e.db, a.User.ID, nil)
	}
}

func TestSessions(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	second, secondToken := testenv.NewSession(t, e.db, a.User.ID, nil)
	testenv.NewSession(t, e.db, a.User.ID, nil)
	for _, r := range [][2]string{{"GET", "/user/sessions"}, {"DELETE", "/user/sessions"}, {"DELETE", "/user/sessions/1"}} {
		e.want(401, 1, r[0], r[1], "", nil)
	}
	list := e.want(200, 0, "GET", "/user/sessions", a.Token, nil)
	if len(list.List()) != 3 || strings.Contains(string(list.Raw), second.Token) {
		t.Fatal(string(list.Raw))
	}
	e.want(404, 404, "DELETE", "/user/sessions/abc", a.Token, nil)
	e.want(404, 404, "DELETE", "/user/sessions/"+str(b.Session.ID), a.Token, nil)
	e.want(204, 0, "DELETE", "/user/sessions/"+str(second.ID), a.Token, nil)
	e.want(401, 1, "GET", "/user/sessions", secondToken, nil)
	e.want(204, 0, "DELETE", "/user/sessions", a.Token, nil)
	if got := e.want(200, 0, "GET", "/user/sessions", a.Token, nil); len(got.List()) != 1 {
		t.Error(string(got.Raw))
	}
	e.want(200, 0, "GET", "/user/sessions", b.Token, nil)
}

func TestResendEmail(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	previous := shared.SendMail
	sent := 0
	shared.SendMail = func(string, extra.Email) error { sent++; return nil }
	t.Cleanup(func() { shared.SendMail = previous })
	const path = "/user/account/email/resend"
	body := M{"email": a.User.Email, "password": testenv.Password}
	e.want(400, 5, "POST", path, "", M{"email": a.User.Email})
	e.want(401, 1001, "POST", path, "", M{"email": a.User.Email, "password": "errada"})
	e.want(409, 1002, "POST", path, "", body) // já verificado
	e.db.Model(&a.User).Update("email_verified", false)
	e.want(200, 0, "POST", path, "", body)
	e.want(409, 1003, "POST", path, "", body) // menos de um minuto
	if sent != 1 {
		t.Errorf("enviados: %d", sent)
	}
}
