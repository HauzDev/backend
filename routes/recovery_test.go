package routes_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/internal/testenv"
	"hauz.dev/api/routes/shared"
)

const recoveryTestSecret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"

// otpAccount cria uma conta com OTP ligado e 12 códigos de recuperação.
func otpAccount(t *testing.T, e env, name string) (*testenv.Account, []string) {
	a := testenv.NewAccount(t, e.db, name)
	e.db.Model(&a.User).Updates(M{"otp_secret": recoveryTestSecret, "otp_enabled": true})
	seed, codes, err := extra.RecoveryCodesGenerate()
	e.ok(err)
	e.ok(db_helpers.ReplaceRecoveryCodes(a.User.ID, seed, codes, e.db))
	return a, codes
}

func TestRecoveryCodesStoredHashed(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	res := e.want(200, 0, "POST", "/user/me/otp/renew", a.Token, M{"password": testenv.Password})
	if e.count(&tables.RecoveryCode{}, "user_id = ?", a.User.ID) != 0 {
		t.Fatal("códigos gravados antes da confirmação")
	}
	done := e.want(200, 0, "POST", "/user/me/otp/verify", a.Token, M{"req_id": res.Str("req_id"), "code": testenv.TOTP(res.Str("secret"), 0)})
	codes := done.Obj()["recovery_codes"].([]any)
	if e.count(&tables.RecoveryCode{}, "user_id = ? AND used_at IS NULL", a.User.ID) != 12 {
		t.Fatal("esperava 12 códigos")
	}
	var user tables.User
	e.ok(e.db.First(&user, "id = ?", a.User.ID).Error)
	if user.RecoverySeed == nil || *user.RecoverySeed == "" {
		t.Fatal("sem seed")
	}
	first := codes[0].(string)
	if e.count(&tables.RecoveryCode{}, "user_id = ? AND hash = ?", a.User.ID, extra.Sha256(*user.RecoverySeed+" "+first)) != 1 {
		t.Error("hash diferente de sha256(seed + espaço + código)")
	}
	if e.count(&tables.RecoveryCode{}, "hash = ?", first) != 0 {
		t.Error("código em texto puro")
	}
	got := e.want(200, 0, "GET", "/user/me/otp/recovery-codes", a.Token, nil)
	if str(got.Obj()["remaining"]) != "12" {
		t.Error(got.Obj())
	}
}

func TestRecoveryCodeLogin(t *testing.T) {
	e := setup(t)
	a, codes := otpAccount(t, e, "ana")
	login := func() string {
		return e.want(403, 3, "POST", "/user/account/login", "", M{"email": a.User.Email, "password": testenv.Password}).Str("req_id")
	}
	const verify = "/user/me/otp/verify"
	e.want(400, 5, "POST", verify, "", M{"req_id": login(), "code": "123456", "recovery_code": codes[0]})
	e.want(401, 1002, "POST", verify, "", M{"req_id": login(), "recovery_code": "aaaaaa-bbbbbb"})
	ok := e.want(201, 0, "POST", verify, "", M{"req_id": login(), "recovery_code": strings.ToUpper(codes[0])})
	if sessionCookie(ok) == "" {
		t.Error("sem cookie")
	}
	e.want(401, 1002, "POST", verify, "", M{"req_id": login(), "recovery_code": codes[0]}) // já usado
	if e.count(&tables.RecoveryCode{}, "user_id = ? AND used_at IS NULL", a.User.ID) != 11 {
		t.Error("o código não foi gasto")
	}
}

func TestRecoveryCodeLimitedActions(t *testing.T) {
	e := setup(t)
	a, codes := otpAccount(t, e, "ana")
	const verify = "/user/me/otp/verify"

	// Trocar a senha (logado) não aceita código de recuperação.
	res := e.want(403, 3, "PATCH", "/user/me/password", a.Token, M{"current_password": testenv.Password, "new_password": "Zk3!pLm8@qRt5#vBn1&hJd"})
	e.want(400, 1001, "POST", verify, a.Token, M{"req_id": res.Str("req_id"), "recovery_code": codes[0]})

	// Reiniciar a lista com um código da lista atual.
	res = e.want(403, 3, "POST", "/user/me/otp/recovery-codes", a.Token, nil)
	got := e.want(200, 0, "POST", verify, a.Token, M{"req_id": res.Str("req_id"), "recovery_code": codes[1]})
	fresh, _ := got.Obj()["recovery_codes"].([]any)
	if len(fresh) != 12 || e.count(&tables.RecoveryCode{}, "user_id = ? AND used_at IS NULL", a.User.ID) != 12 {
		t.Fatal(got.Obj())
	}
	res = e.want(403, 3, "DELETE", "/user/me/otp", a.Token, nil)
	e.want(401, 1002, "POST", verify, a.Token, M{"req_id": res.Str("req_id"), "recovery_code": codes[2]}) // lista antiga

	// Reiniciar com o OTP.
	e.db.Model(&a.User).Update("otp_last_step", 0)
	res = e.want(403, 3, "POST", "/user/me/otp/recovery-codes", a.Token, nil)
	got = e.want(200, 0, "POST", verify, a.Token, M{"req_id": res.Str("req_id"), "code": testenv.TOTP(recoveryTestSecret, 0)})
	fresh, _ = got.Obj()["recovery_codes"].([]any)

	// Desligar o OTP com um código novo apaga a lista.
	res = e.want(403, 3, "DELETE", "/user/me/otp", a.Token, nil)
	e.want(200, 0, "POST", verify, a.Token, M{"req_id": res.Str("req_id"), "recovery_code": strings.TrimSpace(fresh[0].(string))})
	if e.count(&tables.RecoveryCode{}, "user_id = ?", a.User.ID) != 0 || e.count(&tables.User{}, "id = ? AND recovery_seed IS NULL AND NOT otp_enabled", a.User.ID) != 1 {
		t.Error("lista não foi apagada")
	}
}

func TestPasswordResetNeedsSecondFactor(t *testing.T) {
	e := setup(t)
	t.Setenv("PASSWORD_RESET_URL", "https://site.teste/nova-senha")
	a, codes := otpAccount(t, e, "alice")
	mails := make(chan string, 4)
	previous := shared.SendMail
	shared.SendMail = func(_ string, m extra.Email) error { mails <- m.Text(); return nil }
	t.Cleanup(func() { shared.SendMail = previous })

	e.want(200, 0, "POST", "/user/account/password/forgot", "", M{"email": a.User.Email})
	var body string
	select {
	case body = <-mails:
	case <-time.After(5 * time.Second):
		t.Fatal("e-mail não enviado")
	}
	link, err := url.Parse(strings.Fields(body[strings.Index(body, "?token="):])[0])
	e.ok(err)
	token := link.Query().Get("token")

	const password = "Uma-senha-nova-bem-longa-93!x"
	res := e.want(403, 3, "POST", "/user/account/password/reset", "", M{"token": token, "new_password": password})
	if e.count(&tables.User{}, "id = ?", a.User.ID) != 1 {
		t.Fatal("conta sumiu")
	}
	// Ainda não trocou: a senha antiga continua valendo.
	e.want(403, 3, "POST", "/user/account/login", "", M{"email": a.User.Email, "password": testenv.Password})
	e.want(401, 1002, "POST", "/user/me/otp/verify", "", M{"req_id": res.Str("req_id"), "recovery_code": "aaaaaa-bbbbbb"})
	res = e.want(403, 3, "POST", "/user/account/password/reset", "", M{"token": token, "new_password": password})
	ok := e.want(201, 0, "POST", "/user/me/otp/verify", "", M{"req_id": res.Str("req_id"), "recovery_code": codes[3]})
	if sessionCookie(ok) == "" || ok.Str("message_code") != "PASSWORD_CHANGED" {
		t.Error("não entrou:", ok.Obj())
	}
	e.want(403, 3, "POST", "/user/account/login", "", M{"email": a.User.Email, "password": password})
	e.want(400, 1001, "POST", "/user/account/password/reset", "", M{"token": token, "new_password": password})
}
