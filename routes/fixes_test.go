package routes_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/internal/testenv"
	"hauz.dev/api/routes/shared"
)

func TestLogoutAndMe(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "alice")
	me := e.want(200, 0, "GET", "/user/me", a.Token, nil)
	if me.Str("username") != "alice" || me.Str("email") == "" || str(me.Obj()["id"]) != str(a.User.ID) {
		t.Error("me:", string(me.Raw))
	}
	if s := e.want(200, 0, "GET", "/user/sessions", a.Token, nil); field(s.JSON, "0.current") != true {
		t.Error("sessão atual não marcada:", string(s.Raw))
	}
	e.want(204, 0, "POST", "/user/account/logout", a.Token, nil)
	e.want(401, 1, "GET", "/user/me", a.Token, nil)
	e.want(401, 1, "POST", "/user/account/logout", "", nil)
}

func TestPasswordReset(t *testing.T) {
	e := setup(t)
	t.Setenv("PASSWORD_RESET_URL", "https://site.teste/nova-senha")
	a := testenv.NewAccount(t, e.db, "alice")
	mails := make(chan string, 4)
	previous := shared.SendMail
	shared.SendMail = func(_ string, m extra.Email) error { mails <- m.Text(); return nil }
	t.Cleanup(func() { shared.SendMail = previous })

	e.want(200, 0, "POST", "/user/account/password/forgot", "", M{"email": "ninguem@teste.dev"})
	e.want(200, 0, "POST", "/user/account/password/forgot", "", M{"email": a.User.Email})
	var body string
	select {
	case body = <-mails:
	case <-time.After(5 * time.Second):
		t.Fatal("e-mail não enviado")
	}
	start := strings.Index(body, "?token=")
	if start < 0 {
		t.Fatal("sem link:", body)
	}
	link, err := url.Parse(strings.Fields(body[start:])[0])
	e.ok(err)
	token := link.Query().Get("token")

	const password = "Uma-senha-nova-bem-longa-93!x"
	e.want(400, 1002, "POST", "/user/account/password/reset", "", M{"token": token, "new_password": "123"})
	e.want(201, 0, "POST", "/user/account/password/reset", "", M{"token": token, "new_password": password}) // já entra
	e.want(400, 1001, "POST", "/user/account/password/reset", "", M{"token": token, "new_password": password})
	e.want(401, 1, "GET", "/user/me", a.Token, nil)
	e.want(201, 0, "POST", "/user/account/login", "", M{"email": a.User.Email, "password": password})
}

func TestOrganizationInviteFlow(t *testing.T) {
	e := setup(t)
	owner := testenv.NewAccount(t, e.db, "alice")
	b := testenv.NewAccount(t, e.db, "bruno")
	c := testenv.NewAccount(t, e.db, "carla")
	org := testenv.NewOrg(t, e.db, owner, "acme")
	base := fmt.Sprintf("/organizations/%d/members", org.Organization.ID)
	id := func(a *testenv.Account) string { return base + "/id/" + str(a.User.ID) }

	e.want(204, 0, "POST", base+"/bruno/invite", owner.Token, nil)
	e.want(204, 0, "POST", base+"/carla/invite", owner.Token, nil)
	e.want(404, 5, "POST", base+"/ninguem/invite", owner.Token, nil)
	n := e.want(200, 0, "GET", "/user/me/notifications", b.Token, nil)
	if field(n.JSON, "notifications.0.type") != "ORGANIZATION_INVITE" {
		t.Error("sem notificação:", string(n.Raw))
	}
	inv := e.want(200, 0, "GET", "/organizations/invites", b.Token, nil)
	if str(field(inv.JSON, "0.organization_id")) != str(org.Organization.ID) {
		t.Error("convite não listado:", string(inv.Raw))
	}
	e.want(204, 0, "DELETE", id(c), c.Token, nil) // recusa
	e.want(404, 5, "POST", id(c), c.Token, nil)
	e.want(204, 0, "POST", id(b), b.Token, nil)   // aceita
	e.want(204, 0, "DELETE", id(b), b.Token, nil) // sai
	e.want(403, 0, "GET", base, b.Token, nil)
	e.want(403, 12, "DELETE", id(owner), owner.Token, nil) // o dono não sai
}

func TestOrganizationPostsAndCommunities(t *testing.T) {
	e := setup(t)
	owner := testenv.NewAccount(t, e.db, "alice")
	voter := testenv.NewAccount(t, e.db, "bruno")
	manager := testenv.NewAccount(t, e.db, "carla")
	org := testenv.NewOrg(t, e.db, owner, "acme")
	role := func(name string, pos uint8, perm db_enums.OrganizationRolePerm) tables.OrganizationRole {
		r := tables.OrganizationRole{OrganizationID: org.Organization.ID, Name: name, Position: pos, Permissions: uint64(perm)}
		e.ok(e.db.Omit("Organization").Create(&r).Error)
		return r
	}
	org.Add(t, e.db, voter, "accepted", role("curtidor", 20, db_enums.OrganizationRolePermPostVote))
	org.Add(t, e.db, manager, "accepted", role("cargos", 21, db_enums.OrganizationRolePermManageRoles))
	low := role("baixo", 100, 0)
	oid := org.Organization.ID

	post := testenv.NewPost(t, e.db, owner, "oi")
	like := fmt.Sprintf("/posts/%d/like", post.ID)
	e.want(201, 0, "POST", like, voter.Token, M{"type": "UPVOTE", "organization_id": oid})
	e.want(201, 0, "DELETE", like, voter.Token, M{"organization_id": oid})
	e.want(201, 0, "POST", like, voter.Token, M{"type": "UPVOTE"})
	e.want(201, 0, "DELETE", like, voter.Token, nil) // corpo opcional
	q := e.want(201, 0, "POST", fmt.Sprintf("/posts/%d/quote", post.ID), voter.Token, M{"title": "T", "data": []M{{"type": "TEXT", "content": "x"}}})
	if field(q.JSON, "post.title") != "T" {
		t.Error("título da citação:", string(q.Raw))
	}

	e.want(204, 0, "POST", fmt.Sprintf("/organizations/%d/members/bruno/roles/%d", oid, low.ID), manager.Token, nil)

	p := e.want(201, 0, "POST", "/posts", owner.Token, M{"organization_id": oid, "data": []M{{"type": "TEXT", "content": "org"}}})
	url := "/posts/" + str(field(p.JSON, "post.id"))
	e.want(403, 12, "DELETE", url, owner.Token, nil)
	e.want(403, 13, "DELETE", url, voter.Token, M{"organization_id": oid})
	e.want(200, 0, "DELETE", url, owner.Token, M{"organization_id": oid})

	e.want(403, 13, "POST", "/communities/daorg", voter.Token, M{"preset": "BASIC", "organization_id": oid})
	e.want(200, 0, "POST", "/communities/daorg", owner.Token, M{"preset": "BASIC", "organization_id": oid})
	var ownerProfile uint64
	e.ok(e.db.Raw("SELECT owner_id FROM communities WHERE lc_name = 'daorg'").Scan(&ownerProfile).Error)
	if ownerProfile != org.Organization.ProfileID {
		t.Error("dono não é a organização")
	}
	e.want(409, 1001, "DELETE", fmt.Sprintf("/organizations/%d", oid), owner.Token, M{"password": testenv.Password})
	e.want(403, 14, "DELETE", "/communities/daorg", owner.Token, M{"password": testenv.Password})
	e.want(204, 0, "DELETE", "/communities/daorg", owner.Token, M{"password": testenv.Password, "organization_id": oid})
}

func TestFollowAndCommunityFixes(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "alice")
	b := testenv.NewAccount(t, e.db, "bruno")
	c := testenv.NewAccount(t, e.db, "carla")
	e.want(200, 0, "POST", "/profiles/alice/follow", b.Token, nil)
	e.want(200, 0, "PATCH", "/user/profile/privacy", a.Token, M{"is_private": true})
	if r := e.want(200, 0, "POST", "/profiles/alice/follow", b.Token, nil); r.Str("status") != "accepted" {
		t.Error("rebaixou:", string(r.Raw))
	}
	e.want(200, 0, "POST", "/profiles/alice/follow", c.Token, nil)
	e.want(204, 0, "DELETE", "/profiles/alice/follow-requests/carla", a.Token, nil)
	e.want(404, 1001, "DELETE", "/profiles/alice/follow-requests/carla", a.Token, nil)
	e.want(404, 1001, "DELETE", "/profiles/alice/follow-requests/bruno", a.Token, nil) // aceito não é pedido

	comm := testenv.NewCommunity(t, e.db, a, "golang", db_enums.CommunityVisibilityTypePublic)
	e.want(201, 0, "POST", "/communities/golang/channels", a.Token, M{"name": "n", "type": 1})
	e.want(201, 0, "POST", "/communities/golang/channels", a.Token, M{"name": "s", "type": "1"})
	e.want(401, 1, "POST", "/communities/golang/members/bruno/roles", "", M{"role_id": 1})
	testenv.Join(t, e.db, comm.ID, c)
	e.want(204, 0, "POST", "/communities/golang/mod/user/carla/ban", a.Token, nil)
	role := e.want(201, 0, "POST", "/communities/golang/roles", a.Token, M{"name": "vip", "position": 50, "permissions": 2})
	e.want(404, 12, "POST", "/communities/golang/members/carla/roles", a.Token, M{"role_id": role.Obj()["id"]})
	e.ok(e.db.Model(&tables.Community{}).Where("id = ?", comm.ID).Update("suspended_at", time.Now()).Error)
	e.want(403, 18, "POST", "/communities/golang/join", b.Token, nil)
}

func TestFeedPagination(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "alice")
	b := testenv.NewAccount(t, e.db, "bruno")
	testenv.Follow(t, e.db, b, a)
	for i := range 12 {
		testenv.NewPost(t, e.db, a, fmt.Sprint("post ", i))
	}
	size := func(query string) int { return len(e.want(200, 0, "GET", "/feed"+query, b.Token, nil).List()) }
	// page=0 começa a rolagem; as seguintes continuam de onde parou, sem repetir, até acabar.
	seen := map[any]bool{}
	for page, want := range []int{5, 5, 2, 0} {
		list := e.want(200, 0, "GET", fmt.Sprintf("/feed?limit=5&page=%d", page), b.Token, nil).List()
		if len(list) != want {
			t.Fatal("página", page, len(list))
		}
		for _, item := range list {
			id := item.(map[string]any)["id"]
			if seen[id] {
				t.Error("repetida:", id)
			}
			seen[id] = true
		}
	}
	if size("") != 10 {
		t.Error("recomeço")
	}
}
