package routes_test

import (
	"testing"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func staffAccount(e env, name string, role db_enums.UserRole) *testenv.Account {
	e.Helper()
	a := testenv.NewAccount(e.T, e.db, name)
	e.ok(e.db.Model(&tables.User{}).Where("id = ?", a.User.ID).Update("role", uint64(role)).Error)
	return a
}

func TestPlatformPermissions(t *testing.T) {
	e := setup(t)
	user := testenv.NewAccount(t, e.db, "ana")
	mod := staffAccount(e, "moder", db_enums.UserRoleModerator)
	reason := M{"reason": "x"}
	routes := []struct {
		method, path string
		body         any
		adminOnly    bool
	}{
		{"GET", "/moderation/reports", nil, false}, {"GET", "/moderation/reports/1", nil, false},
		{"PATCH", "/moderation/reports/1", M{"status": "RESOLVED"}, false}, {"DELETE", "/moderation/posts/1", reason, false},
		{"POST", "/moderation/posts/1/restore", reason, false},
		{"POST", "/moderation/users/ana/punishments", M{"type": "WARN", "reason": "x"}, false},
		{"GET", "/moderation/users/ana/punishments", nil, false}, {"DELETE", "/moderation/punishments/1", nil, false},
		{"PUT", "/moderation/users/ana/role", M{"role": "MEMBER"}, true}, {"DELETE", "/moderation/communities/com", reason, true},
		{"GET", "/moderation/audit-logs", nil, false},
		{"POST", "/moderation/users/ana/punishments", M{"type": "BAN", "reason": "x"}, true},
	}
	for _, r := range routes {
		e.want(401, 1, r.method, r.path, "", r.body)
		e.want(403, 17, r.method, r.path, user.Token, r.body)
		if r.adminOnly {
			e.want(403, 17, r.method, r.path, mod.Token, r.body)
		}
	}
}

func TestPlatformReportsAndContent(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	mod := staffAccount(e, "moder", db_enums.UserRoleModerator)
	admin := staffAccount(e, "adm", db_enums.UserRoleAdmin)
	p := testenv.NewPost(t, e.db, a, "ruim")
	e.want(204, 0, "POST", "/posts/"+str(p.ID)+"/report", b.Token, M{"reason": "SPAM"})

	list := e.want(200, 0, "GET", "/moderation/reports", mod.Token, nil)
	if len(list.List()) != 1 || str(field(list.JSON, "0.profile.username")) != "ana" || str(field(list.JSON, "0.post.fragments.0.content")) != "ruim" {
		t.Fatal(string(list.Raw))
	}
	url := "/moderation/reports/" + str(field(list.JSON, "0.id"))
	e.want(404, 1001, "GET", "/moderation/reports/x", mod.Token, nil)
	e.want(404, 1001, "GET", "/moderation/reports/999", mod.Token, nil)
	e.want(200, 0, "GET", url, mod.Token, nil)
	e.want(404, 1001, "PATCH", "/moderation/reports/x", mod.Token, M{"status": "RESOLVED"})
	e.want(400, 5, "PATCH", url, mod.Token, M{"status": "OPEN"})
	e.want(204, 0, "PATCH", url, mod.Token, M{"status": "DISMISSED", "note": "n"})
	e.want(404, 1003, "PATCH", url, mod.Token, M{"status": "RESOLVED"})
	if got := e.want(200, 0, "GET", "/moderation/reports?status=dismissed", mod.Token, nil); len(got.List()) != 1 {
		t.Error(string(got.Raw))
	}

	post := "/moderation/posts/" + str(p.ID)
	reason := M{"reason": "regra"}
	e.want(404, 11, "DELETE", "/moderation/posts/x", mod.Token, reason)
	e.want(400, 5, "DELETE", post, mod.Token, M{})
	e.want(404, 11, "DELETE", "/moderation/posts/999", mod.Token, reason)
	e.want(409, 1003, "POST", post+"/restore", mod.Token, reason)
	e.want(204, 0, "DELETE", post, mod.Token, reason)
	e.want(409, 1003, "DELETE", post, mod.Token, reason)
	e.want(404, 11, "GET", "/posts/"+str(p.ID), "", nil)
	if got := e.want(200, 0, "GET", "/posts/"+str(p.ID), a.Token, nil); got.Obj()["removed"] != true {
		t.Error("autor sem a marca de removida:", string(got.Raw))
	}
	if e.count(&tables.Notification{}, "profile_id = ? AND type = ?", a.Profile.ID, db_enums.NotificationModeration) != 1 {
		t.Error("autor é avisado")
	}
	e.want(204, 0, "POST", post+"/restore", mod.Token, reason)
	e.want(200, 0, "GET", "/posts/"+str(p.ID), a.Token, nil)

	testenv.NewCommunity(t, e.db, a, "com", "")
	e.want(400, 5, "DELETE", "/moderation/communities/com", admin.Token, M{})
	e.want(404, 9, "DELETE", "/moderation/communities/nada", admin.Token, reason)
	e.want(204, 0, "DELETE", "/moderation/communities/com", admin.Token, reason)
	logs := e.want(200, 0, "GET", "/moderation/audit-logs", mod.Token, nil)
	if len(logs.List()) != 4 || str(field(logs.JSON, "0.action")) != "community_removed" {
		t.Error(string(logs.Raw))
	}
}

func TestPunishmentsAndRoles(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	mod := staffAccount(e, "moder", db_enums.UserRoleModerator)
	admin := staffAccount(e, "adm", db_enums.UserRoleAdmin)
	const url = "/moderation/users/ana/punishments"
	for _, bad := range []M{{}, {"type": "X", "reason": "x"}, {"type": "WARN"}, {"type": "SUSPEND", "reason": "x"}, {"type": "WARN", "reason": "x", "duration_minutes": 5}, {"type": "WARN", "reason": "x", "level": 5}} {
		e.want(400, 5, "POST", url, mod.Token, bad)
	}
	warn := M{"type": "WARN", "reason": "x"}
	e.want(404, 1001, "POST", "/moderation/users/ninguem/punishments", mod.Token, warn)
	testenv.NewProfile(t, e.db, "solto")
	e.want(404, 1001, "POST", "/moderation/users/solto/punishments", mod.Token, warn)
	e.want(403, 1002, "POST", "/moderation/users/adm/punishments", mod.Token, warn)
	e.want(201, 0, "POST", url, mod.Token, warn)
	e.want(200, 0, "GET", "/user/profile", a.Token, nil) // aviso não desloga

	res := e.want(201, 0, "POST", url, mod.Token, M{"type": "SUSPEND", "reason": "x", "duration_minutes": 60, "level": 2})
	id := str(res.Obj()["id"])
	e.want(401, 1, "GET", "/user/profile", a.Token, nil)
	ban := e.want(201, 0, "POST", url, admin.Token, M{"type": "BAN", "reason": "x"})

	if got := e.want(200, 0, "GET", url, mod.Token, nil); len(got.List()) != 3 {
		t.Error(string(got.Raw))
	}
	e.want(404, 1001, "GET", "/moderation/users/ninguem/punishments", mod.Token, nil)
	e.want(404, 1001, "DELETE", "/moderation/punishments/x", mod.Token, nil)
	e.want(404, 1001, "DELETE", "/moderation/punishments/999", mod.Token, nil)
	e.want(403, 1002, "DELETE", "/moderation/punishments/"+str(ban.Obj()["id"]), mod.Token, nil)
	e.want(204, 0, "DELETE", "/moderation/punishments/"+id, mod.Token, nil)
	e.want(409, 1003, "DELETE", "/moderation/punishments/"+id, mod.Token, nil)

	const role = "/moderation/users/moder/role"
	e.want(400, 5, "PUT", role, admin.Token, M{"role": "OWNER"})
	e.want(404, 1001, "PUT", "/moderation/users/ninguem/role", admin.Token, M{"role": "MEMBER"})
	e.want(403, 1002, "PUT", role, admin.Token, M{"role": "ADMIN"})
	e.want(403, 1002, "PUT", "/moderation/users/adm/role", admin.Token, M{"role": "MEMBER"})
	e.want(204, 0, "PUT", role, admin.Token, M{"role": "MEMBER"})
	e.want(403, 17, "GET", "/moderation/reports", mod.Token, nil)
}
