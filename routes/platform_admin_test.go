package routes_test

import (
	"testing"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestAdminTools(t *testing.T) {
	e := setup(t)
	user := testenv.NewAccount(t, e.db, "ana")
	testenv.NewAccount(t, e.db, "bia")
	mod := staffAccount(e, "moder", db_enums.UserRoleModerator)
	admin := staffAccount(e, "adm", db_enums.UserRoleAdmin)

	for _, p := range []string{"/moderation/stats", "/moderation/staff", "/moderation/users", "/moderation/users/ana"} {
		e.want(401, 1, "GET", p, "", nil)
		e.want(403, 17, "GET", p, user.Token, nil)
		e.want(403, 17, "GET", p, mod.Token, nil)
	}
	e.want(403, 17, "GET", "/moderation/punishments", user.Token, nil)
	e.want(200, 0, "GET", "/moderation/punishments", mod.Token, nil)

	stats := e.want(200, 0, "GET", "/moderation/stats", admin.Token, nil)
	if str(field(stats.JSON, "users")) != str(e.count(&tables.User{}, "true")) || str(field(stats.JSON, "staff")) != "2" {
		t.Error(string(stats.Raw))
	}
	if got := e.want(200, 0, "GET", "/moderation/staff", admin.Token, nil); len(got.List()) != 2 || str(field(got.JSON, "0.role")) != "ADMIN" {
		t.Error(string(got.Raw))
	}
	if got := e.want(200, 0, "GET", "/moderation/users?q=AN", admin.Token, nil); len(got.List()) != 1 || str(field(got.JSON, "0.username")) != "ana" {
		t.Error(string(got.Raw))
	}
	if got := e.want(200, 0, "GET", "/moderation/users?q=%25", admin.Token, nil); len(got.List()) != 0 {
		t.Error("% é literal", string(got.Raw))
	}
	if got := e.want(200, 0, "GET", "/moderation/users?role=moderator", admin.Token, nil); len(got.List()) != 1 {
		t.Error(string(got.Raw))
	}
	e.want(404, 1001, "GET", "/moderation/users/ninguem", admin.Token, nil)
	if got := e.want(200, 0, "GET", "/moderation/users/ana", admin.Token, nil); str(field(got.JSON, "role")) != "MEMBER" || field(got.JSON, "banned") != false {
		t.Error(string(got.Raw))
	}

	e.want(201, 0, "POST", "/moderation/users/ana/punishments", admin.Token, M{"type": "BAN", "reason": "x"})
	if got := e.want(200, 0, "GET", "/moderation/users?banned=true", admin.Token, nil); len(got.List()) != 1 {
		t.Error(string(got.Raw))
	}
	if got := e.want(200, 0, "GET", "/moderation/punishments?active=true&type=ban", admin.Token, nil); len(got.List()) != 1 || str(field(got.JSON, "0.username")) != "ana" {
		t.Error(string(got.Raw))
	}

	// Sessões e 2FA
	e.want(404, 1001, "DELETE", "/moderation/users/ninguem/sessions", admin.Token, M{})
	e.want(403, 1002, "DELETE", "/moderation/users/adm/sessions", admin.Token, M{})
	e.want(204, 0, "DELETE", "/moderation/users/bia/sessions", admin.Token, M{"reason": "x"})
	e.want(409, 1003, "DELETE", "/moderation/users/bia/otp", admin.Token, M{})
	bia := testenv.NewAccount(t, e.db, "caio")
	e.ok(e.db.Model(&tables.User{}).Where("id = ?", bia.User.ID).Update("otp_enabled", true).Error)
	e.want(204, 0, "DELETE", "/moderation/users/caio/otp", admin.Token, M{"reason": "perdeu o app"})
	if e.count(&tables.User{}, "id = ? AND otp_enabled = false", bia.User.ID) != 1 {
		t.Error("2FA não foi desligado")
	}
	e.want(200, 0, "GET", "/moderation/audit-logs?action=user_otp_reset", admin.Token, nil)
}
