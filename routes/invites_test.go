package routes_test

import (
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestInvites(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	mod := e.staff("modera", db_enums.UserRoleModerator)
	adm := e.staff("chefe", db_enums.UserRoleAdmin)

	e.want(403, 0, "POST", "/moderation/users/ana/invites", mod.Token, nil)
	e.want(403, 0, "POST", "/moderation/invites", mod.Token, nil)
	e.want(400, 0, "POST", "/moderation/users/ana/invites", adm.Token, M{"quantity": 1001})
	e.want(404, 0, "POST", "/moderation/users/ninguem/invites", adm.Token, nil)
	e.want(201, 0, "POST", "/moderation/users/ana/invites", adm.Token, M{"quantity": 3})
	e.want(201, 0, "POST", "/moderation/invites", adm.Token, nil)
	if n := e.count(&tables.Invite{}, "owned_by_id = ?", b.User.ID); n != 1 {
		t.Fatalf("convites de bia: %d", n)
	}

	notes := e.want(200, 0, "GET", "/user/me/notifications", b.Token, nil)
	if str(field(notes.JSON, "notifications.0.type")) != "INVITE_RECEIVED" || field(notes.JSON, "notifications.0.actor") != nil {
		t.Errorf("notificação: %s", notes.Raw)
	}

	list := e.want(200, 0, "GET", "/user/me/invites", a.Token, nil).List()
	if len(list) != 4 || str(field(list, "0.status")) != "AVAILABLE" || field(list, "0.code") != nil {
		t.Fatalf("lista: %v", list)
	}
	id := str(field(list, "0.id"))
	url := "/user/me/invites/" + id + "/code"

	e.want(404, 1001, "POST", url, b.Token, nil)
	e.want(409, 1003, "DELETE", url, a.Token, nil)
	code := e.want(201, 0, "POST", url, a.Token, nil).Str("code")
	if again := e.want(200, 0, "POST", url, a.Token, nil).Str("code"); again != code || !db_helpers.InviteValid(code, e.db) {
		t.Fatalf("código: %q, %q", code, again)
	}
	e.want(204, 0, "DELETE", url, a.Token, nil)
	if db_helpers.InviteValid(code, e.db) {
		t.Error("código revogado continua válido")
	}

	// O código expira; o convite não.
	code = e.want(201, 0, "POST", url, a.Token, nil).Str("code")
	e.ok(e.db.Model(&tables.Invite{}).Where("code = ?", code).Update("code_expires_at", time.Now().Add(-time.Minute)).Error)
	if db_helpers.InviteValid(code, e.db) || db_helpers.ConsumeInvite(code, mod.User.ID, e.db) == nil {
		t.Error("código expirado foi aceito")
	}
	code = e.want(201, 0, "POST", url, a.Token, nil).Str("code")

	// Convite usado: mostra quem usou e não aceita mais nenhuma mudança.
	usedID := str(field(list, "1.id"))
	usedURL := "/user/me/invites/" + usedID + "/code"
	usedCode := e.want(201, 0, "POST", usedURL, a.Token, nil).Str("code")
	p := testenv.NewProfile(t, e.db, "caio")
	caio := tables.User{Email: "caio@teste.dev", Password: "!", ProfileID: &p.ID}
	e.ok(e.db.Create(&caio).Error)
	e.ok(db_helpers.ConsumeInvite(usedCode, caio.ID, e.db))
	got := e.want(200, 0, "GET", "/user/me/invites", a.Token, nil)
	if str(field(got.JSON, "1.status")) != "USED" || str(field(got.JSON, "1.used_by.username")) != "caio" || field(got.JSON, "1.code") != nil {
		t.Errorf("convite usado: %s", got.Raw)
	}
	e.want(409, 1002, "POST", usedURL, a.Token, nil)
	e.want(409, 1002, "DELETE", usedURL, a.Token, nil)
	e.want(409, 0, "DELETE", "/moderation/users/ana/invites/"+usedID, adm.Token, nil)

	admin := "/moderation/users/ana/invites"
	e.want(403, 0, "GET", admin, mod.Token, nil)
	e.want(403, 0, "DELETE", admin+"/"+id, mod.Token, nil)
	if got := e.want(200, 0, "GET", admin, adm.Token, nil); str(field(got.JSON, "0.status")) != "PENDING" || field(got.JSON, "0.code") != nil {
		t.Errorf("lista do admin: %s", got.Raw)
	}
	e.want(404, 0, "DELETE", "/moderation/users/bia/invites/"+id, adm.Token, nil)
	e.want(204, 0, "DELETE", admin+"/"+id, adm.Token, nil)
	e.want(409, 0, "DELETE", admin+"/"+id, adm.Token, nil)
	e.want(409, 1002, "POST", url, a.Token, nil)
	if db_helpers.InviteValid(code, e.db) {
		t.Error("convite revogado pelo admin continua válido")
	}
}

func TestModerationAudit(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	com := testenv.NewCommunity(t, e.db, a, "sala", db_enums.CommunityVisibilityTypePublic)

	role := e.want(201, 0, "POST", "/communities/sala/roles", a.Token, M{"name": "x", "position": 100, "permissions": 0})
	roleURL := "/communities/sala/roles/" + str(field(role.JSON, "id"))
	e.want(200, 0, "PATCH", roleURL, a.Token, M{"name": "y"})
	e.want(204, 0, "DELETE", roleURL, a.Token, nil)
	for _, action := range []uint64{db_enums.CommunityAuditRoleCreated, db_enums.CommunityAuditRoleUpdated, db_enums.CommunityAuditRoleDeleted} {
		if e.count(&tables.CommunityAuditLog{}, "community_id = ? AND action_flag = ?", com.ID, action) != 1 {
			t.Errorf("sem auditoria da ação %d", action)
		}
	}
	e.want(204, 0, "DELETE", "/communities/sala", a.Token, M{"password": testenv.Password})
	if e.count(&tables.PlatformAuditLog{}, "action = ?", "community_deleted") != 1 {
		t.Error("exclusão sem auditoria")
	}
}

// A conversão dos dados antigos em JSON, e a ausência de colunas JSON depois dela.
func TestAuditDetailsColumns(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	org := testenv.NewOrg(t, e.db, a, "empresa")
	orgID := org.Organization.ID
	e.want(200, 0, "PATCH", "/user/profile", a.Token, M{"organization_id": orgID, "name": "Novo"})
	e.rename(a, e.passkey(a), &orgID, "empresa2", 200, 0)
	logs := e.want(200, 0, "GET", "/organizations/audit-logs?organization_id="+str(org.Organization.ID), a.Token, nil)
	if str(field(logs.JSON, "0.name")) != "empresa2" || str(field(logs.JSON, "0.old_name")) != "empresa" || str(field(logs.JSON, "1.name")) != "Novo" {
		t.Errorf("auditoria: %s", logs.Raw)
	}
}
