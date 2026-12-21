package routes_test

import (
	"strings"
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func (e env) staff(name string, role db_enums.UserRole) *testenv.Account {
	e.Helper()
	a := testenv.NewAccount(e.T, e.db, name)
	e.ok(e.db.Model(&tables.User{}).Where("id = ?", a.User.ID).Update("role", uint64(role)).Error)
	return a
}

func TestOrganizationRequests(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	mod := e.staff("modera", db_enums.UserRoleModerator)
	adm := e.staff("chefe", db_enums.UserRoleAdmin)

	// Sem OTP nem passkey, não dá para pedir uma organização.
	e.want(403, 1002, "POST", "/organizations", a.Token, M{"username": "Empresa"})
	e.ok(e.db.Model(&tables.User{}).Where("id = ?", a.User.ID).Updates(map[string]any{"otp_secret": "JBSWY3DPEHPK3PXP", "otp_enabled": true}).Error)

	id := str(e.want(202, 0, "POST", "/organizations", a.Token, M{"username": "Empresa"}).Obj()["request_id"])
	e.want(409, 5, "POST", "/organizations", a.Token, M{"username": "empresa"})
	e.want(202, 0, "POST", "/organizations", a.Token, M{"username": "dois"})
	other := str(e.want(202, 0, "POST", "/organizations", a.Token, M{"username": "tres"}).Obj()["request_id"])
	e.want(409, 1001, "POST", "/organizations", a.Token, M{"username": "quatro"})
	if got := e.want(200, 0, "GET", "/organizations/requests", a.Token, nil); len(got.List()) != 3 {
		t.Error(string(got.Raw))
	}
	if got := e.want(200, 0, "GET", "/organizations", a.Token, nil); len(got.List()) != 0 {
		t.Error("organização criada sem aprovação")
	}

	e.want(403, 17, "GET", "/moderation/organization-requests", mod.Token, nil)
	e.want(403, 17, "PATCH", "/moderation/organization-requests/"+id, a.Token, M{"status": "APPROVED"})
	if got := e.want(200, 0, "GET", "/moderation/organization-requests", adm.Token, nil); str(field(got.JSON, "0.requester.username")) != "ana" {
		t.Error(string(got.Raw))
	}
	e.want(200, 0, "PATCH", "/moderation/organization-requests/"+id, adm.Token, M{"status": "APPROVED"})
	e.want(409, 1003, "PATCH", "/moderation/organization-requests/"+id, adm.Token, M{"status": "REJECTED"})
	e.want(204, 0, "PATCH", "/moderation/organization-requests/"+other, adm.Token, M{"status": "REJECTED", "note": "não"})
	if got := e.want(200, 0, "GET", "/organizations", a.Token, nil); str(field(got.JSON, "0.profile.username")) != "Empresa" {
		t.Error(string(got.Raw))
	} else if field(got.JSON, "0.id") == nil || field(got.JSON, "0.permissions") == nil {
		t.Error("lista sem id ou permissões: " + string(got.Raw))
	}
}

func TestAdminSkipsNameFilter(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	adm := e.staff("chefe", db_enums.UserRoleAdmin)
	e.want(400, 5, "POST", "/organizations", a.Token, M{"username": "hauz"})
	e.want(201, 0, "POST", "/organizations", adm.Token, M{"username": "hauz"})
	e.want(403, 1001, "POST", "/communities/hauz", a.Token, M{"preset": "BASIC"})
	e.want(200, 0, "POST", "/communities/hauz", adm.Token, M{"preset": "BASIC"})
	e.want(403, 1001, "POST", "/communities/search", adm.Token, M{"preset": "BASIC"})
	e.rename(a, e.passkey(a), nil, "admin", 400, 5)
	e.rename(adm, e.passkey(adm), nil, "admin", 200, 0)
}

func TestVerification(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	mod := e.staff("modera", db_enums.UserRoleModerator)
	adm := e.staff("chefe", db_enums.UserRoleAdmin)
	org := testenv.NewOrg(t, e.db, a, "empresa")
	_ = org

	text := strings.Repeat("a", 40)
	body := M{"full_name": "Ana Silva", "message": text, "proof": text, "links": []string{"https://ana.dev"}}
	e.want(400, 5, "POST", "/user/profile/verification", a.Token, M{"full_name": "Ana Silva", "message": text, "proof": text, "links": []string{"javascript:alert(1)"}})
	e.want(201, 0, "POST", "/user/profile/verification", a.Token, body)
	e.want(409, 1002, "POST", "/user/profile/verification", a.Token, body)
	if got := e.want(200, 0, "GET", "/user/profile/verification", a.Token, nil); field(got.JSON, "next_allowed_at") == nil {
		t.Error(string(got.Raw))
	}

	list := "/moderation/verification-requests"
	e.want(403, 17, "GET", list, mod.Token, nil)
	got := e.want(200, 0, "GET", list, adm.Token, nil)
	id := str(field(got.JSON, "0.id"))
	e.want(204, 0, "PATCH", list+"/"+id, adm.Token, M{"status": "APPROVED"})
	if got := e.want(200, 0, "GET", "/profiles/ana", "", nil); !strings.Contains(string(got.Raw), `"verification":"USER"`) {
		t.Error(string(got.Raw))
	}
	e.want(409, 1001, "POST", "/user/profile/verification", a.Token, body)

	// Trocar o username tira o selo, mas o prazo de 6 meses continua.
	e.rename(a, e.passkey(a), nil, "outra", 200, 0)
	e.want(409, 1002, "POST", "/user/profile/verification", a.Token, body)
	e.ok(e.db.Model(&tables.VerificationRequest{}).Where("1 = 1").Update("created_at", time.Now().AddDate(0, -7, 0)).Error)
	e.want(201, 0, "POST", "/user/profile/verification", a.Token, body)

	url := "/moderation/profiles/empresa/verification"
	grant := M{"type": "GOVERNMENT", "reason": "ok"}
	e.want(403, 17, "PUT", url, mod.Token, grant)
	e.want(400, 5, "PUT", url, adm.Token, M{"type": "USER", "reason": "ok"})
	e.want(400, 5, "PUT", "/moderation/profiles/outra/verification", adm.Token, grant)
	e.want(204, 0, "PUT", url, adm.Token, grant)
	e.want(204, 0, "DELETE", url, adm.Token, M{"reason": "ok"})
}

func TestStaffHierarchy(t *testing.T) {
	e := setup(t)
	testenv.NewAccount(t, e.db, "ana")
	adm := e.staff("chefe", db_enums.UserRoleAdmin)
	owner := e.staff("dona", db_enums.UserRoleOwner)
	url := "/moderation/users/ana/role"
	e.want(204, 0, "PUT", url, adm.Token, M{"role": "MODERATOR"})
	e.want(403, 1002, "PUT", url, adm.Token, M{"role": "ADMIN"})
	e.want(204, 0, "PUT", url, owner.Token, M{"role": "ADMIN"})
	e.want(403, 1002, "PUT", url, adm.Token, M{"role": "MEMBER"})
	e.want(204, 0, "PUT", url, owner.Token, M{"role": "MEMBER"})
}
