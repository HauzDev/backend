package routes_test

import (
	"testing"

	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/internal/testenv"
)

func TestCommunityVerification(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	adm := e.staff("chefe", db_enums.UserRoleAdmin)
	e.want(200, 0, "POST", "/communities/golang", a.Token, M{"preset": "BASIC"})
	path := "/moderation/communities/golang/verification"
	e.want(403, 17, "PUT", path, a.Token, M{"type": "GOVERNMENT", "reason": "x"})
	e.want(400, 5, "PUT", path, adm.Token, M{"type": "USER", "reason": "x"})
	e.want(204, 0, "PUT", path, adm.Token, M{"type": "GOVERNMENT", "reason": "oficial"})
	if got := e.want(200, 0, "GET", "/communities/golang", a.Token, nil); field(got.JSON, "verification") != "GOVERNMENT" {
		t.Error("sem selo: " + string(got.Raw))
	}
	e.want(204, 0, "DELETE", path, adm.Token, M{"reason": "engano"})
	if got := e.want(200, 0, "GET", "/communities/golang", a.Token, nil); field(got.JSON, "verification") != nil {
		t.Error("o selo ficou: " + string(got.Raw))
	}
}

func TestEmailImportantSetting(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	if got := e.want(200, 0, "PATCH", "/user/me/notifications", a.Token, M{}); field(got.JSON, "email_important") != false {
		t.Error("deveria começar desligado: " + string(got.Raw))
	}
	if got := e.want(200, 0, "PATCH", "/user/me/notifications", a.Token, M{"email_important": true}); field(got.JSON, "email_important") != true {
		t.Error(string(got.Raw))
	}
}
