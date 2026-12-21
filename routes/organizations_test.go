package routes_test

import (
	"strings"
	"testing"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestOrganizationLifecycle(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	body := M{"username": "Empresa", "name": "Nome", "bio": "bio", "pronouns": "x"}
	for _, bad := range []M{{}, {"username": "a!"}, {"username": "admin"}, {"username": "ok1", "name": strings.Repeat("a", 51)}, {"username": "ok1", "bio": strings.Repeat("a", 701)}, {"username": "ok1", "pronouns": strings.Repeat("a", 31)}} {
		e.want(400, 5, "POST", "/organizations", a.Token, bad)
	}
	e.want(401, 1, "POST", "/organizations", "", body)
	e.want(409, 5, "POST", "/organizations", a.Token, M{"username": "BIA"})
	e.ok(e.db.Model(&tables.User{}).Where("id = ?", a.User.ID).Update("role", uint64(db_enums.UserRoleAdmin)).Error)
	res := e.want(201, 0, "POST", "/organizations", a.Token, body)
	e.ok(e.db.Model(&tables.User{}).Where("id = ?", a.User.ID).Update("role", uint64(db_enums.UserRoleMember)).Error)
	id := str(res.Obj()["id"])
	url := "/organizations/" + id

	if got := e.want(200, 0, "GET", "/profiles/Empresa/achievements", b.Token, nil); len(got.List()) != 0 {
		t.Error("organização nasce com conquistas escondidas:", string(got.Raw))
	}
	e.want(401, 1, "GET", "/organizations", "", nil)
	if got := e.want(200, 0, "GET", "/organizations", a.Token, nil); str(field(got.JSON, "0.profile.username")) != "Empresa" {
		t.Error(string(got.Raw))
	}
	if got := e.want(200, 0, "GET", "/organizations", b.Token, nil); len(got.List()) != 0 {
		t.Error(string(got.Raw))
	}

	e.want(404, 8, "GET", "/organizations/x", a.Token, nil)
	e.want(401, 1, "GET", url, "", nil)
	e.want(404, 8, "GET", "/organizations/1", a.Token, nil)
	e.want(403, 8, "GET", url, b.Token, nil)
	if got := e.want(200, 0, "GET", url, a.Token, nil); str(field(got.JSON, "profile.username")) != "Empresa" || len(field(got.JSON, "roles").([]any)) != 2 {
		t.Error(string(got.Raw))
	}

	audit := "/organizations/audit-logs?organization_id=" + id
	e.want(400, 5, "GET", "/organizations/audit-logs", a.Token, nil)
	e.want(400, 5, "GET", "/organizations/audit-logs?organization_id=x", a.Token, nil)
	e.want(401, 1, "GET", audit, "", nil)
	e.want(404, 8, "GET", "/organizations/audit-logs?organization_id=1", a.Token, nil)
	e.want(403, 8, "GET", audit, b.Token, nil)
	if got := e.want(200, 0, "GET", audit, a.Token, nil); str(field(got.JSON, "0.action_flag")) != "1" || str(field(got.JSON, "0.action")) != "organization_created" || str(field(got.JSON, "0.author.username")) != "ana" {
		t.Error(string(got.Raw))
	}

	var org tables.Organization
	e.ok(e.db.First(&org, "id = ?", id).Error)
	staff := testenv.NewAccount(t, e.db, "staff")
	e.ok(e.db.Omit("Organization", "User", "Roles").Create(&tables.OrganizationMember{OrganizationID: org.ID, UserID: staff.User.ID, Status: "accepted"}).Error)
	e.want(403, 13, "GET", audit, staff.Token, nil)

	// Perfil e username: PATCH /user/profile (e /username) com organization_id.
	patch := M{"name": "Outro", "bio": "nova", "pronouns": "y"}
	withOrg := func(m M, id any) M {
		out := M{"organization_id": id}
		for k, v := range m {
			out[k] = v
		}
		return out
	}
	e.want(400, 5, "PATCH", "/user/profile", a.Token, withOrg(M{}, org.ID))
	for _, bad := range []M{{"name": strings.Repeat("a", 51)}, {"bio": strings.Repeat("a", 161)}, {"pronouns": strings.Repeat("a", 31)}} {
		e.want(400, 5, "PATCH", "/user/profile", a.Token, withOrg(bad, org.ID))
	}
	e.want(400, 8, "PATCH", "/user/profile", a.Token, withOrg(patch, 1))
	e.want(401, 1, "PATCH", "/user/profile", "", withOrg(patch, org.ID))
	e.want(403, 12, "PATCH", "/user/profile", b.Token, withOrg(patch, org.ID))
	e.want(403, 13, "PATCH", "/user/profile", staff.Token, withOrg(patch, org.ID))
	e.want(200, 0, "PATCH", "/user/profile", a.Token, withOrg(patch, org.ID))
	auth := e.passkey(a)
	orgID := org.ID
	e.rename(a, auth, &orgID, "admin", 400, 5)
	e.want(403, 13, "PATCH", "/user/profile/username", staff.Token, M{"organization_id": orgID, "username": "Nova_Empresa", "password": testenv.Password})
	e.rename(a, auth, &orgID, "ANA", 409, 1002)
	e.rename(a, auth, &orgID, "Nova_Empresa", 200, 0)
	if e.count(&tables.Profile{}, "id = ? AND username = 'Nova_Empresa' AND lc_username = 'nova_empresa' AND name = 'Outro' AND bio = 'nova' AND pronoun = 'y'", org.ProfileID) != 1 {
		t.Error("perfil da organização")
	}

	pw := M{"password": testenv.Password}
	e.want(401, 1002, "DELETE", url, a.Token, M{"password": "errada"})
	e.want(404, 8, "DELETE", "/organizations/x", a.Token, nil)
	e.want(401, 1, "DELETE", url, "", pw)
	e.want(404, 8, "DELETE", "/organizations/1", a.Token, pw)
	e.want(403, 13, "DELETE", url, staff.Token, pw)
	// A conta tem passkey: a exclusão pede o segundo fator.
	step := e.want(403, 3, "DELETE", url, a.Token, pw)
	e.want(204, 0, "POST", "/user/me/passkey/verify", a.Token, M{"req_id": step.Str("req_id"), "credential": auth.assert(step.Obj()["passkey_options"])})
	if e.count(&tables.Organization{}, "true") != 0 {
		t.Error("não apagou")
	}
}

type orgWorld struct {
	env
	boss, manager, staff, out *testenv.Account
	org                       *testenv.Org
	url                       string
}

func newOrgWorld(t *testing.T) orgWorld {
	e := setup(t)
	w := orgWorld{env: e,
		boss: testenv.NewAccount(t, e.db, "chefe"), manager: testenv.NewAccount(t, e.db, "gerente"),
		staff: testenv.NewAccount(t, e.db, "staff"), out: testenv.NewAccount(t, e.db, "fora"),
	}
	w.org = testenv.NewOrg(t, e.db, w.boss, "empresa")
	w.org.Add(t, e.db, w.manager, "accepted", w.org.Manager)
	w.org.Add(t, e.db, w.staff, "accepted", w.org.Member)
	w.url = "/organizations/" + str(w.org.Organization.ID)
	return w
}

func (w orgWorld) member(a *testenv.Account) string { return w.url + "/members/id/" + str(a.User.ID) }

func TestOrganizationMembers(t *testing.T) {
	w := newOrgWorld(t)
	invite := w.member(w.out)

	w.want(404, 8, "GET", "/organizations/x/members", w.boss.Token, nil)
	w.want(401, 1, "GET", w.url+"/members", "", nil)
	w.want(404, 8, "GET", "/organizations/1/members", w.boss.Token, nil)
	w.want(403, 8, "GET", w.url+"/members", w.out.Token, nil)
	if got := w.want(200, 0, "GET", w.url+"/members", w.staff.Token, nil); len(got.List()) != 3 || strings.Contains(string(got.Raw), "@teste.dev") {
		t.Error(string(got.Raw))
	}

	for _, method := range []string{"POST", "DELETE"} {
		w.want(404, 8, method, "/organizations/x/members/id/1", w.boss.Token, nil)
		w.want(404, 5, method, w.url+"/members/id/x", w.boss.Token, nil)
		w.want(401, 1, method, invite, "", nil)
		w.want(404, 8, method, "/organizations/1/members/id/"+str(w.out.User.ID), w.boss.Token, nil)
	}
	w.want(404, 5, "POST", w.url+"/members/id/999", w.boss.Token, nil)
	w.want(404, 5, "POST", invite, w.out.Token, nil) // aceitar sem convite
	other := testenv.NewAccount(t, w.db, "outra")
	w.want(403, 8, "POST", w.member(other), w.out.Token, nil)
	w.want(403, 13, "POST", invite, w.staff.Token, nil)
	w.want(409, 5, "POST", w.member(w.staff), w.boss.Token, nil)
	w.want(200, 0, "PATCH", "/user/me/privacy", other.Token, M{"allow_organization_invites": false})
	w.want(403, 12, "POST", w.member(other), w.boss.Token, nil)
	w.want(204, 0, "POST", invite, w.manager.Token, nil)
	w.want(403, 8, "GET", w.url, w.out.Token, nil) // ainda pendente
	w.want(204, 0, "POST", invite, w.out.Token, nil)
	w.want(200, 0, "GET", w.url, w.out.Token, nil)

	w.want(403, 12, "DELETE", w.member(w.boss), w.boss.Token, nil) // o dono não sai
	w.want(403, 8, "DELETE", w.member(w.staff), other.Token, nil)
	w.want(403, 13, "DELETE", w.member(w.out), w.staff.Token, nil)
	w.want(403, 13, "DELETE", w.member(w.boss), w.manager.Token, nil)
	w.want(204, 0, "DELETE", invite, w.manager.Token, nil)
	if w.count(&tables.OrganizationMember{}, "user_id = ?", w.out.User.ID) != 0 {
		t.Error("não removeu")
	}
}

func TestOrganizationRoles(t *testing.T) {
	w := newOrgWorld(t)
	roles := w.url + "/roles"
	post := uint64(db_enums.OrganizationRolePermPost)
	audit := uint64(db_enums.OrganizationRolePermAuditLogView)
	body := M{"name": " Editor ", "position": 50, "permissions": post}

	w.want(404, 8, "POST", "/organizations/x/roles", w.boss.Token, body)
	for _, bad := range []M{{}, {"name": " "}, {"name": strings.Repeat("a", 51)}, {"name": "x", "position": 0}, {"name": "x", "position": 255}} {
		w.want(400, 5, "POST", roles, w.boss.Token, bad)
	}
	w.want(401, 1, "POST", roles, "", body)
	w.want(404, 8, "POST", "/organizations/1/roles", w.boss.Token, body)
	w.want(403, 8, "POST", roles, w.out.Token, body)
	w.want(403, 13, "POST", roles, w.staff.Token, body)
	w.want(403, 13, "POST", roles, w.manager.Token, with(body, "position", 5))
	w.want(403, 13, "POST", roles, w.manager.Token, with(body, "permissions", audit))
	res := w.want(201, 0, "POST", roles, w.manager.Token, body)
	id := str(res.Obj()["id"])
	one := roles + "/" + id
	w.want(200, 0, "GET", one+"/access", w.boss.Token, nil)
	w.want(401, 1, "GET", one+"/access", "", nil)
	if res.Str("name") != "Editor" {
		t.Error(res.Obj())
	}
	w.want(409, 5, "POST", roles, w.boss.Token, body) // nome ou posição repetidos
	w.want(201, 0, "POST", roles, w.boss.Token, M{"name": "Auditor", "permissions": audit})

	patch := M{"name": "Redator", "position": 60, "permissions": post}
	w.want(404, 8, "PATCH", "/organizations/x/roles/"+id, w.boss.Token, patch)
	w.want(404, 5, "PATCH", roles+"/x", w.boss.Token, patch)
	for _, bad := range []M{{}, {"name": " "}, {"name": strings.Repeat("a", 51)}} {
		w.want(400, 5, "PATCH", one, w.boss.Token, bad)
	}
	w.want(401, 1, "PATCH", one, "", patch)
	w.want(404, 8, "PATCH", "/organizations/1/roles/"+id, w.boss.Token, patch)
	w.want(403, 8, "PATCH", one, w.out.Token, patch)
	w.want(403, 13, "PATCH", one, w.staff.Token, patch)
	// O cargo padrão de membro não muda de nome nem de posição.
	w.want(400, 5, "PATCH", roles+"/"+str(w.org.Member.ID), w.boss.Token, patch)
	for _, protected := range []uint64{w.org.Owner.ID, 999} {
		w.want(404, 5, "PATCH", roles+"/"+str(protected), w.boss.Token, patch)
	}
	w.want(403, 13, "PATCH", roles+"/"+str(w.org.Manager.ID), w.manager.Token, patch)
	w.want(403, 13, "PATCH", one, w.manager.Token, M{"position": 5})
	w.want(403, 13, "PATCH", one, w.boss.Token, M{"position": 255})
	w.want(403, 13, "PATCH", one, w.manager.Token, M{"permissions": audit})
	w.want(409, 5, "PATCH", one, w.boss.Token, M{"position": 10})
	w.want(204, 0, "PATCH", one, w.manager.Token, patch)

	// Atribuir e retirar cargos.
	assign := w.url + "/members/staff/roles/" + id
	for _, method := range []string{"POST", "DELETE"} {
		w.want(404, 8, method, "/organizations/x/members/staff/roles/1", w.boss.Token, nil)
		w.want(404, 5, method, w.url+"/members/staff/roles/x", w.boss.Token, nil)
		w.want(401, 1, method, assign, "", nil)
		w.want(404, 8, method, "/organizations/1/members/staff/roles/"+id, w.boss.Token, nil)
		w.want(403, 8, method, assign, w.out.Token, nil)
		w.want(403, 13, method, assign, w.staff.Token, nil)
		w.want(404, 5, method, w.url+"/members/ninguem/roles/"+id, w.boss.Token, nil)
		w.want(404, 5, method, w.url+"/members/empresa/roles/"+id, w.boss.Token, nil)
		w.want(404, 5, method, w.url+"/members/fora/roles/"+id, w.boss.Token, nil)
		w.want(404, 5, method, w.url+"/members/staff/roles/"+str(w.org.Owner.ID), w.boss.Token, nil)
		w.want(403, 13, method, w.url+"/members/staff/roles/"+str(w.org.Manager.ID), w.manager.Token, nil)
	}
	w.want(204, 0, "POST", assign, w.manager.Token, nil)
	w.want(409, 5, "POST", assign, w.manager.Token, nil)
	w.want(204, 0, "DELETE", assign, w.manager.Token, nil)
	if w.count(&tables.OrganizationMemberRole{}, "organization_role_id = ?", id) != 0 {
		t.Error("não retirou")
	}
}

func TestOrganizationCommunityRestriction(t *testing.T) {
	w := newOrgWorld(t)
	c := testenv.NewCommunity(t, w.db, w.out, "liberada", "")
	testenv.NewCommunity(t, w.db, w.out, "proibida", "")
	url := w.member(w.staff) + "/communities"
	set := M{"restricted": true, "communities": []string{"LIBERADA", "liberada"}}

	w.want(404, 8, "GET", "/organizations/x/members/id/1/communities", w.boss.Token, nil)
	w.want(404, 5, "GET", w.url+"/members/id/x/communities", w.boss.Token, nil)
	w.want(401, 1, "GET", url, "", nil)
	w.want(404, 8, "GET", "/organizations/1/members/id/1/communities", w.boss.Token, nil)
	w.want(403, 8, "GET", url, w.out.Token, nil)
	w.want(403, 13, "GET", w.member(w.manager)+"/communities", w.staff.Token, nil)
	w.want(404, 5, "GET", w.member(w.out)+"/communities", w.boss.Token, nil)
	w.want(200, 0, "GET", url, w.staff.Token, nil) // o próprio

	w.want(400, 5, "PUT", url, w.boss.Token, "[")
	w.want(400, 5, "PUT", url, w.boss.Token, M{"restricted": true, "communities": make([]string, 101)})
	w.want(403, 13, "PUT", url, w.staff.Token, set)
	w.want(403, 13, "PUT", w.member(w.boss)+"/communities", w.manager.Token, set)
	w.want(404, 9, "PUT", url, w.boss.Token, M{"restricted": true, "communities": []string{"nada"}})
	w.want(204, 0, "PUT", url, w.manager.Token, set)
	got := w.want(200, 0, "GET", url, w.boss.Token, nil)
	if got.Obj()["restricted"] != true || len(field(got.JSON, "communities").([]any)) != 1 {
		t.Error(string(got.Raw))
	}

	// A restrição vale para as ações em nome da organização.
	org := w.org.Organization.ID
	w.db.Model(&w.org.Member).Update("permissions", uint64(db_enums.OrganizationRolePermPost))
	as := M{"organization_id": org}
	w.want(204, 0, "POST", "/communities/liberada/join", w.staff.Token, as)
	w.want(403, 13, "POST", "/communities/proibida/join", w.staff.Token, as)
	w.want(403, 13, "GET", "/communities/proibida?organization_id="+str(org), w.staff.Token, nil)
	w.want(204, 0, "POST", "/communities/proibida/join", w.manager.Token, as)
	general := testenv.Channel(t, w.db, c.ID, "geral")
	post := func(name string, channel uint64) M {
		return M{"data": []M{text("x")}, "organization_id": org, "community": name, "channel_id": channel}
	}
	w.want(201, 0, "POST", "/posts", w.staff.Token, post("liberada", general.ID))
	w.want(403, 13, "POST", "/posts", w.staff.Token, post("proibida", 1))
	forbidden := testenv.NewPost(t, w.db, w.out, "x", testenv.InChannel(testenv.Channel(t, w.db, mustCommunity(w.env, "proibida"), "geral")), testenv.WithEvent(3600e9))
	w.want(403, 13, "POST", "/posts/"+str(forbidden.ID)+"/like", w.staff.Token, with(as, "type", "UPVOTE"))
	w.want(403, 13, "POST", "/events/"+str(forbidden.Fragments[0].ID)+"/attendees", w.staff.Token, as)
	w.want(403, 13, "POST", "/posts", w.staff.Token, M{"data": []M{text("x")}, "organization_id": org, "parent_id": forbidden.ID})
	mine := w.want(200, 0, "GET", "/communities?organization_id="+str(org), w.staff.Token, nil)
	if len(mine.List()) != 1 {
		t.Error(string(mine.Raw))
	}
	w.want(400, 5, "POST", "/posts", w.staff.Token, strings.Repeat("a", 1<<20+2)+"?")

	// Quem é restrito não se libera nem concede o que não tem.
	w.want(204, 0, "PUT", w.member(w.manager)+"/communities", w.boss.Token, set)
	w.want(403, 13, "PUT", url, w.manager.Token, M{"restricted": false})
	w.want(403, 13, "PUT", url, w.manager.Token, M{"restricted": true, "communities": []string{"proibida"}})
	// Convite feito por alguém restrito herda a restrição.
	novice := testenv.NewAccount(t, w.db, "nova")
	w.want(204, 0, "POST", w.member(novice), w.manager.Token, nil)
	if w.count(&tables.OrganizationAccessEntry{}, "subject_id = ?", novice.User.ID) != 1 {
		t.Error("restrição herdada")
	}
	w.want(204, 0, "PUT", url, w.boss.Token, M{"restricted": false})
	w.want(204, 0, "POST", "/communities/proibida/join", w.staff.Token, as)
}

func TestOrganizationAccessBlockAndRoles(t *testing.T) {
	w := newOrgWorld(t)
	c := testenv.NewCommunity(t, w.db, w.out, "aberta", "")
	testenv.NewCommunity(t, w.db, w.out, "fechada", "")
	ch := testenv.Channel(t, w.db, c.ID, "geral")
	url := w.member(w.staff) + "/access"
	org := str(w.org.Organization.ID)

	w.want(400, 5, "PUT", url, w.boss.Token, M{})
	w.want(400, 5, "PUT", url, w.boss.Token, M{"communities": M{"mode": "x"}})
	w.want(404, 9, "PUT", url, w.boss.Token, M{"communities": M{"mode": "block", "names": []string{"nada"}}})
	w.want(204, 0, "PUT", url, w.boss.Token, M{"communities": M{"mode": "block", "names": []string{"fechada"}}, "channels": M{"mode": "block", "ids": []uint64{ch.ID}}})
	got := w.want(200, 0, "GET", url, w.boss.Token, nil)
	if field(got.JSON, "communities").(map[string]any)["mode"] != "block" {
		t.Error(string(got.Raw))
	}
	w.db.Model(&w.org.Member).Update("permissions", uint64(db_enums.OrganizationRolePermPost))
	as := M{"organization_id": w.org.Organization.ID}
	w.want(403, 13, "GET", "/communities/fechada?organization_id="+org, w.staff.Token, nil)
	w.want(403, 13, "GET", "/communities/aberta/channels/"+str(ch.ID)+"?organization_id="+org, w.staff.Token, nil)
	w.want(204, 0, "POST", "/communities/aberta/join", w.staff.Token, as)
	w.want(204, 0, "PUT", url, w.boss.Token, M{"communities": M{"mode": "all"}, "channels": M{"mode": "all"}})
	w.want(204, 0, "POST", "/communities/fechada/join", w.staff.Token, as)
}
