package routes_test

import (
	"net/url"
	"strings"
	"testing"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/internal/testenv"
	"hauz.dev/api/routes/shared"
)

// captureMail troca o envio de e-mail e devolve o token do último link enviado.
func captureMail(t *testing.T) func() string {
	var last string
	original := shared.SendMail
	shared.SendMail = func(_ string, m extra.Email) error {
		for _, line := range strings.Split(m.Text(), "\n") {
			if u, err := url.Parse(line); err == nil && u.Query().Get("token") != "" {
				last = u.Query().Get("token")
			}
		}
		return nil
	}
	t.Cleanup(func() { shared.SendMail = original })
	return func() string { return last }
}

func TestEmailVerification(t *testing.T) {
	e := setup(t)
	token := captureMail(t)
	invite := testenv.NewInvite(t, e.db, nil, nil)
	login := M{"email": "nova@teste.dev", "password": testenv.Password}
	e.want(201, 0, "POST", "/user/account/register", "", M{"email": "nova@teste.dev", "password": testenv.Password, "terms_accepted": true, "invite_code": invite.Code})
	first := token()
	if first == "" {
		t.Fatal("cadastro não enviou o link")
	}
	e.want(401, 1002, "POST", "/user/account/login", "", login)

	const verify = "/user/account/email/verify"
	e.want(400, 5, "POST", verify, "", M{})
	e.want(400, 1001, "POST", verify, "", M{"token": "nada"})
	e.want(200, 0, "POST", verify, "", M{"token": first})
	e.want(400, 1001, "POST", verify, "", M{"token": first}) // uso único
	res := e.want(201, 0, "POST", "/user/account/login", "", login)

	// Trocar o e-mail pede nova confirmação, e o link vale só para o endereço atual.
	session := sessionCookie(res)
	change := func(email string) {
		e.want(200, 0, "PATCH", "/user/me/email", session, M{"email": email, "password": testenv.Password})
	}
	change("errado@teste.dev")
	stale := token()
	change("certo@teste.dev")
	current := token()
	e.want(400, 1001, "POST", verify, "", M{"token": stale})
	e.want(200, 0, "POST", verify, "", M{"token": current})
	e.want(201, 0, "POST", "/user/account/login", "", M{"email": "certo@teste.dev", "password": testenv.Password})
}

func TestVerificationAfterRename(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	admin := testenv.NewAccount(t, e.db, "chefe")
	e.ok(e.db.Model(&admin.User).Update("role", db_enums.UserRoleOwner).Error)
	text := strings.Repeat("x", 40)
	created := e.want(201, 0, "POST", "/user/profile/verification", a.Token, M{"full_name": "Ana Silva", "message": text, "proof": text, "links": []string{"https://ana.dev"}})
	url := "/moderation/verification-requests/" + str(created.Obj()["id"])

	e.rename(a, e.passkey(a), nil, "outronome", 200, 0)
	e.want(409, 1005, "PATCH", url, admin.Token, M{"status": "APPROVED"})
	var profile tables.Profile
	e.ok(e.db.First(&profile, "id = ?", a.Profile.ID).Error)
	if profile.Verification != db_enums.VerificationNone {
		t.Error("selo concedido")
	}
	e.want(204, 0, "PATCH", url, admin.Token, M{"status": "REJECTED"})
}
