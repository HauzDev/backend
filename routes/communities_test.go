package routes_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

// world é uma comunidade com dona, moderador (posição 27), membro e uma pessoa de fora.
type world struct {
	env
	owner, mod, member, out *testenv.Account
	c                       *tables.Community
}

func newWorld(t *testing.T) world {
	e := setup(t)
	w := world{env: e,
		owner: testenv.NewAccount(t, e.db, "dona"), mod: testenv.NewAccount(t, e.db, "moder"),
		member: testenv.NewAccount(t, e.db, "membro"), out: testenv.NewAccount(t, e.db, "fora"),
	}
	w.c = testenv.NewCommunity(t, e.db, w.owner, "com", "")
	testenv.Join(t, e.db, w.c.ID, w.mod, testenv.Role(t, e.db, w.c.ID, 27))
	testenv.Join(t, e.db, w.c.ID, w.member)
	return w
}

func (w world) channel(name string) tables.CommunityChannel {
	return testenv.Channel(w.T, w.db, w.c.ID, name)
}

func (w world) private() {
	w.ok(w.db.Model(&tables.Community{}).Where("id = ?", w.c.ID).Update("visibility", db_enums.CommunityVisibilityTypePrivate).Error)
}

func TestCommunityLifecycle(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	basic := M{"preset": "BASIC"}
	e.want(400, 5, "POST", "/communities/golang", a.Token, M{"preset": "X"})
	e.want(400, 5, "POST", "/communities/a_b", a.Token, basic)
	e.want(403, 1001, "POST", "/communities/search", a.Token, basic)
	res := e.want(200, 0, "POST", "/communities/GoLang", a.Token, basic)
	if res.Str("name") != "GoLang" || res.Str("visibility") != "PUBLIC" {
		t.Error(res.Obj())
	}
	e.want(403, 1001, "POST", "/communities/golang", b.Token, basic)

	get := e.want(200, 0, "GET", "/communities/golang", "", nil)
	if _, has := get.Obj()["me"]; has {
		t.Error("anônimo não tem 'me'")
	}
	if got := e.want(200, 0, "GET", "/communities/golang", a.Token, nil); got.Obj()["me"] == nil {
		t.Error(string(got.Raw))
	}
	e.want(400, 5, "GET", "/communities/a_b", "", nil)
	e.want(404, 9, "GET", "/communities/nada", "", nil)

	e.want(401, 1, "GET", "/communities", "", nil)
	e.want(400, 5, "GET", "/communities?organization_id=x", a.Token, nil)
	if got := e.want(200, 0, "GET", "/communities", a.Token, nil); len(got.List()) != 1 {
		t.Error(string(got.Raw))
	}

	for _, q := range []string{"", "?q=%20", "?q=go&limit=51", "?q=go&limit=-1", "?q=" + strings.Repeat("a", 101), "?q=go&limit=x"} {
		e.want(400, 5, "GET", "/communities/search"+q, "", nil)
	}
	e.want(401, 1, "GET", "/communities/search?q=gol", "", nil)
	if got := e.want(200, 0, "GET", "/communities/search?q=gol", a.Token, nil); len(got.List()) != 1 {
		t.Error(string(got.Raw))
	}

	pw := M{"password": testenv.Password}
	e.want(400, 5, "DELETE", "/communities/a_b", a.Token, pw)
	e.want(400, 5, "DELETE", "/communities/golang", a.Token, nil)
	e.want(401, 1002, "DELETE", "/communities/golang", a.Token, M{"password": "errada"})
	e.want(401, 1, "DELETE", "/communities/golang", "", pw)
	e.want(404, 9, "DELETE", "/communities/nada", a.Token, pw)
	e.want(403, 14, "DELETE", "/communities/golang", b.Token, M{"password": testenv.Password})
	e.want(204, 0, "DELETE", "/communities/golang", a.Token, pw)
	if e.count(&tables.Community{}, "true") != 0 {
		t.Error("não apagou")
	}
}

func TestMoveCommunities(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	for _, name := range []string{"um", "dois", "tres"} {
		e.want(200, 0, "POST", "/communities/"+name, a.Token, M{"preset": "BASIC"})
	}
	e.want(200, 0, "POST", "/communities/alheia", b.Token, M{"preset": "BASIC"})

	order := func(want ...string) {
		t.Helper()
		got := []string{}
		for _, c := range e.want(200, 0, "GET", "/communities", a.Token, nil).List() {
			got = append(got, str(c.(map[string]any)["name"]))
		}
		if !slices.Equal(got, want) {
			t.Error("ordem:", got, "esperada:", want)
		}
	}
	order("um", "dois", "tres")
	before := func(x, y string) M { return M{"community": x, "before": y} }
	after := func(x, y string) M { return M{"community": x, "after": y} }
	e.want(204, 0, "PATCH", "/communities", a.Token, before("Tres", "um"))
	order("tres", "um", "dois")
	e.want(204, 0, "PATCH", "/communities", a.Token, after("tres", "UM"))
	order("um", "tres", "dois")
	// Entrar numa comunidade a coloca no fim.
	e.want(204, 0, "POST", "/communities/alheia/join", a.Token, nil)
	order("um", "tres", "dois", "alheia")
	e.want(204, 0, "PATCH", "/communities", a.Token, after("um", "alheia"))
	order("tres", "dois", "alheia", "um")
	e.want(204, 0, "PATCH", "/communities", a.Token, before("um", "tres"))
	order("um", "tres", "dois", "alheia")

	e.want(401, 1, "PATCH", "/communities", "", before("um", "dois"))
	e.want(400, 5, "PATCH", "/communities", a.Token, M{"community": "um"})
	e.want(400, 5, "PATCH", "/communities", a.Token, M{"community": "um", "before": "dois", "after": "tres"})
	e.want(400, 5, "PATCH", "/communities", a.Token, before("um", "UM"))
	e.want(404, 9, "PATCH", "/communities", a.Token, after("um", "nada"))
	e.want(404, 9, "PATCH", "/communities", b.Token, before("alheia", "um"))
	order("um", "tres", "dois", "alheia")
}

func TestCreateCommunityAnonymous(t *testing.T) {
	e := setup(t)
	e.want(401, 1, "POST", "/communities/golang", "", M{"preset": "BASIC"})
}

func TestMembershipFeedsAndVisibility(t *testing.T) {
	w := newWorld(t)
	general := w.channel("geral")
	testenv.NewPost(t, w.db, w.owner, "oi", testenv.InChannel(general))
	chFeed := "/communities/com/channels/" + str(general.ID) + "/feed"

	for _, path := range []string{"/communities/com/feed", chFeed} {
		// Visitante lê comunidade pública.
		w.want(200, 0, "GET", path, "", nil)
		if got := w.want(200, 0, "GET", path, w.out.Token, nil); len(got.List()) != 1 {
			t.Error(path, string(got.Raw))
		}
	}
	w.want(404, 9, "GET", "/communities/nada/feed", w.out.Token, nil)
	w.want(404, 9, "GET", "/communities/nada/channels/1/feed", w.out.Token, nil)
	w.want(404, 5, "GET", "/communities/com/channels/x/feed", w.out.Token, nil)
	w.want(404, 1001, "GET", "/communities/com/channels/999/feed", w.out.Token, nil)

	for _, action := range []string{"join", "leave"} {
		w.want(400, 5, "POST", "/communities/a_b/"+action, w.out.Token, nil)
		w.want(400, 5, "POST", "/communities/com/"+action, w.out.Token, "[")
		w.want(401, 1, "POST", "/communities/com/"+action, "", nil)
		w.want(404, 9, "POST", "/communities/nada/"+action, w.out.Token, nil)
	}
	w.private()
	w.want(403, 12, "GET", "/communities/com", w.out.Token, nil)
	w.want(403, 12, "GET", "/communities/com/feed", w.out.Token, nil)
	for _, path := range []string{"/communities/com/channels", "/communities/com/members", "/communities/com/roles"} {
		if got := w.want(403, 0, "GET", path, w.out.Token, nil); len(got.List()) != 0 {
			t.Error(path, string(got.Raw))
		}
		w.want(200, 0, "GET", path, w.member.Token, nil)
	}
	w.want(204, 0, "POST", "/communities/com/join", w.out.Token, nil)
	w.want(403, 12, "GET", "/communities/com", w.out.Token, nil) // pedido pendente
	w.want(204, 0, "POST", "/communities/com/leave", w.member.Token, nil)
	w.want(403, 12, "GET", "/communities/com", w.member.Token, nil)

	w.db.Model(&tables.CommunityMember{}).Where("profile_id = ?", w.member.Profile.ID).Update("status", db_enums.CommunityMemberStatusTypeBanned)
	w.want(403, 14, "POST", "/communities/com/join", w.member.Token, nil)
}

func TestLists(t *testing.T) {
	w := newWorld(t)
	for _, kind := range []string{"channels", "members", "roles"} {
		w.want(400, 5, "GET", "/communities/a_b/"+kind, "", nil)
		w.want(404, 9, "GET", "/communities/nada/"+kind, "", nil)
		w.want(200, 0, "GET", "/communities/com/"+kind, w.member.Token, nil)
		if got := w.want(200, 0, "GET", "/communities/com/"+kind, "", nil); len(got.List()) == 0 {
			t.Error(kind)
		}
	}
}

func TestChannels(t *testing.T) {
	w := newWorld(t)
	const base = "/communities/com/channels"
	category := w.channel("Conversas")
	general := w.channel("geral")
	body := M{"name": " novo ", "type": "1"}

	w.want(400, 5, "POST", base, w.owner.Token, M{"name": "x", "type": "3"})
	w.want(400, 5, "POST", base, w.owner.Token, M{"name": " ", "type": "1"})
	w.want(400, 5, "POST", base, w.owner.Token, M{"name": "x", "type": "2", "parent_id": category.ID})
	w.want(401, 1, "POST", base, "", body)
	w.want(404, 9, "POST", "/communities/nada/channels", w.owner.Token, body)
	w.want(403, 14, "POST", base, w.member.Token, body)
	w.want(403, 14, "POST", base, w.member.Token, M{"name": "x", "type": "2"})
	w.want(400, 5, "POST", base, w.owner.Token, M{"name": "x", "type": "1", "parent_id": general.ID})
	res := w.want(201, 0, "POST", base, w.owner.Token, body)
	if res.Str("name") != "novo" {
		t.Error(res.Obj())
	}
	one := base + "/" + str(res.Obj()["id"])

	if got := w.want(200, 0, "GET", one, "", nil); got.Str("name") != "novo" {
		t.Error(string(got.Raw))
	}
	w.want(200, 0, "GET", one, w.member.Token, nil)
	w.want(400, 5, "GET", "/communities/a_b/channels/1", "", nil)
	w.want(404, 5, "GET", base+"/x", "", nil)
	w.want(404, 9, "GET", "/communities/nada/channels/1", "", nil)
	w.want(404, 1001, "GET", base+"/999", "", nil)

	patch := M{"name": "renomeado", "parent_id": category.ID}
	w.want(400, 5, "PATCH", one, w.owner.Token, M{})
	w.want(400, 5, "PATCH", one, w.owner.Token, M{"name": " "})
	w.want(404, 5, "PATCH", base+"/x", w.owner.Token, patch)
	w.want(401, 1, "PATCH", one, "", patch)
	w.want(404, 9, "PATCH", "/communities/nada/channels/1", w.owner.Token, patch)
	w.want(403, 14, "PATCH", one, w.member.Token, patch)
	w.want(404, 1001, "PATCH", base+"/999", w.owner.Token, patch)
	w.want(400, 5, "PATCH", one, w.owner.Token, M{"parent_id": general.ID})
	w.want(400, 5, "PATCH", base+"/"+str(category.ID), w.owner.Token, patch)
	if got := w.want(200, 0, "PATCH", one, w.owner.Token, patch); got.Str("name") != "renomeado" {
		t.Error(string(got.Raw))
	}

	w.want(400, 5, "DELETE", "/communities/a_b/channels/1", w.owner.Token, nil)
	w.want(404, 5, "DELETE", base+"/x", w.owner.Token, nil)
	w.want(401, 1, "DELETE", one, "", nil)
	w.want(404, 9, "DELETE", "/communities/nada/channels/1", w.owner.Token, nil)
	w.want(403, 14, "DELETE", one, w.member.Token, nil)
	w.want(404, 1001, "DELETE", base+"/999", w.owner.Token, nil)
	w.want(204, 0, "DELETE", one, w.owner.Token, nil)
}

func TestChannelPermissions(t *testing.T) {
	w := newWorld(t)
	general := w.channel("geral")
	url := "/communities/com/channels/" + str(general.ID) + "/permissions"
	guest := testenv.Role(t, w.db, w.c.ID, 255)
	view := db_enums.CommunityPermViewChannels
	post := db_enums.CommunityPermPost

	w.want(401, 1, "GET", url, "", nil)
	w.want(400, 5, "GET", "/communities/a_b/channels/1/permissions", w.owner.Token, nil)
	w.want(404, 5, "GET", "/communities/com/channels/x/permissions", w.owner.Token, nil)
	w.want(404, 9, "GET", "/communities/nada/channels/1/permissions", w.owner.Token, nil)
	w.want(404, 1001, "GET", "/communities/com/channels/999/permissions", w.owner.Token, nil)
	w.want(403, 14, "GET", url, w.member.Token, nil)
	got := w.want(200, 0, "GET", url, w.owner.Token, nil)
	if len(field(got.JSON, "role_permissions").([]any)) != 2 {
		t.Error(string(got.Raw))
	}

	// Negar permissões tem um defeito próprio (TestOwnerCanDenyChannelPermissions); aqui só concessões.
	byRole := M{"role_id": guest.ID, "allowed_perms": view}
	for _, bad := range []M{{}, {"role_id": guest.ID, "profile_id": 1}, {"role_id": 0}, {"profile_id": 0},
		{"role_id": guest.ID, "allowed_perms": post, "denied_perms": post}, {"role_id": guest.ID, "allowed_perms": db_enums.CommunityPermAdmin}} {
		w.want(400, 5, "PATCH", url, w.owner.Token, bad)
	}
	w.want(404, 5, "PATCH", "/communities/com/channels/x/permissions", w.owner.Token, byRole)
	w.want(401, 1, "PATCH", url, "", byRole)
	w.want(404, 9, "PATCH", "/communities/nada/channels/1/permissions", w.owner.Token, byRole)
	w.want(404, 1001, "PATCH", "/communities/com/channels/999/permissions", w.owner.Token, byRole)
	w.want(403, 14, "PATCH", url, w.member.Token, byRole)
	w.want(403, 14, "PATCH", url, w.owner.Token, M{"role_id": 999, "allowed_perms": view})
	w.want(403, 14, "PATCH", url, w.owner.Token, M{"role_id": testenv.Role(t, w.db, w.c.ID, 0).ID, "allowed_perms": view})
	w.want(200, 0, "PATCH", url, w.owner.Token, byRole)
	w.want(204, 0, "PATCH", url, w.owner.Token, M{"role_id": guest.ID})

	byMember := M{"profile_id": w.member.Profile.ID, "allowed_perms": post}
	w.want(404, 14, "PATCH", url, w.owner.Token, M{"profile_id": w.out.Profile.ID, "allowed_perms": post})
	w.want(200, 0, "PATCH", url, w.owner.Token, byMember)
	if w.count(&tables.CommunityChannelMemberPerm{}, "profile_id = ?", w.member.Profile.ID) != 1 {
		t.Error("sobrescrita do membro")
	}
	// A listagem identifica de quem é cada sobrescrita.
	got = w.want(200, 0, "GET", url, w.owner.Token, nil)
	for _, raw := range field(got.JSON, "role_permissions").([]any) {
		p := raw.(map[string]any)
		if p["role_id"] == nil || p["community_role"] == nil {
			t.Error("cargo sem identificação:", string(got.Raw))
		}
	}
	mine := field(got.JSON, "member_permissions").([]any)[0].(map[string]any)
	if mine["profile_id"] == nil || !strings.Contains(string(got.Raw), w.member.Profile.Username) {
		t.Error("membro sem identificação:", string(got.Raw))
	}
	w.want(204, 0, "PATCH", url, w.owner.Token, M{"profile_id": w.member.Profile.ID})
}

func TestChannelDenyOverrideIsEnforced(t *testing.T) {
	w := newWorld(t)
	general := w.channel("geral")
	w.ok(w.db.Omit("CommunityChannel", "CommunityMember").Create(&tables.CommunityChannelMemberPerm{
		CommunityChannelID: general.ID, CommunityID: w.c.ID, ProfileID: w.member.Profile.ID, DeniedPerms: db_enums.CommunityPermPost,
	}).Error)
	w.want(403, 14, "POST", "/posts", w.member.Token, with(data(text("x")), "community", "com", "channel_id", general.ID))
}

func TestOwnerCanDenyChannelPermissions(t *testing.T) {
	w := newWorld(t)
	url := "/communities/com/channels/" + str(w.channel("geral").ID) + "/permissions"
	res := w.do("PATCH", url, w.owner.Token, M{"role_id": testenv.Role(t, w.db, w.c.ID, 255).ID, "denied_perms": db_enums.CommunityPermPost})
	if res.Status != 200 {
		testenv.Bug(t, "updatePermissions.go: a checagem DeniedPerms&actorChannelPerms impede negar permissões que o ator tem; nem a dona consegue ("+str(res.Status)+")")
	}
}

func TestOwnerCanCreateChannelInCategory(t *testing.T) {
	w := newWorld(t)
	res := w.do("POST", "/communities/com/channels", w.owner.Token, M{"name": "novo", "type": "1", "parent_id": w.channel("Conversas").ID})
	if res.Status != 201 {
		testenv.Bug(t, "channels/create.go calcula a permissão da categoria com member=nil (como convidado): nem a dona cria canal dentro de categoria ("+str(res.Status)+")")
	}
}

func TestRoles(t *testing.T) {
	w := newWorld(t)
	const base = "/communities/com/roles"
	admin := testenv.NewAccount(t, w.db, "admin2")
	testenv.Join(t, w.db, w.c.ID, admin, testenv.Role(t, w.db, w.c.ID, 15))
	body := M{"name": "Ajudante", "position": 100, "permissions": db_enums.CommunityPermPost, "color": 255}

	for _, bad := range []M{{}, {"name": "x", "position": 0, "permissions": 0}, {"name": "x", "position": 254, "permissions": 0}, {"name": "x", "position": 255, "permissions": 0}, {"name": " ", "position": 9, "permissions": 0}} {
		w.want(400, 5, "POST", base, w.owner.Token, bad)
	}
	w.want(401, 1, "POST", base, "", body)
	w.want(404, 9, "POST", "/communities/nada/roles", w.owner.Token, body)
	w.want(403, 14, "POST", base, w.member.Token, body)
	w.want(403, 14, "POST", base, admin.Token, with(body, "position", 3)) // acima de quem cria
	w.want(400, 5, "POST", base, w.owner.Token, with(body, "position", 27))
	res := w.want(201, 0, "POST", base, w.owner.Token, body)
	id := str(res.Obj()["id"])
	one := base + "/" + id

	patch := M{"name": "Outro", "position": 101, "permissions": db_enums.CommunityPermComment, "color": 1}
	w.want(400, 5, "PATCH", one, w.owner.Token, M{})
	w.want(400, 5, "PATCH", one, w.owner.Token, M{"position": 255})
	w.want(400, 5, "PATCH", one, w.owner.Token, M{"name": " "})
	w.want(404, 5, "PATCH", base+"/x", w.owner.Token, patch)
	w.want(401, 1, "PATCH", one, "", patch)
	w.want(404, 9, "PATCH", "/communities/nada/roles/1", w.owner.Token, patch)
	w.want(403, 14, "PATCH", one, w.member.Token, patch)
	w.want(404, 5, "PATCH", base+"/999", w.owner.Token, patch)
	ownerRole := testenv.Role(t, w.db, w.c.ID, 0)
	w.want(404, 5, "PATCH", base+"/"+str(ownerRole.ID), w.owner.Token, patch)
	w.want(403, 14, "PATCH", base+"/"+str(testenv.Role(t, w.db, w.c.ID, 2).ID), admin.Token, patch)
	w.want(403, 14, "PATCH", one, admin.Token, M{"position": 2})
	w.want(400, 5, "PATCH", one, w.owner.Token, M{"position": 27})
	guest := base + "/" + str(testenv.Role(t, w.db, w.c.ID, 255).ID)
	w.want(400, 5, "PATCH", guest, w.owner.Token, M{"name": "x"})
	w.want(200, 0, "PATCH", guest, w.owner.Token, M{"permissions": db_enums.CommunityPermViewChannels})
	if got := w.want(200, 0, "PATCH", one, w.owner.Token, patch); got.Str("name") != "Outro" || str(got.Obj()["position"]) != "101" {
		t.Error(string(got.Raw))
	}

	members := "/communities/com/members/membro/roles"
	roleID := M{"role_id": mustUint(w.env, id)}
	for _, method := range []string{"POST", "DELETE"} {
		w.want(400, 5, method, members, w.owner.Token, M{})
		w.want(401, 1, method, members, "", roleID)
		w.want(404, 9, method, "/communities/nada/members/membro/roles", w.owner.Token, roleID)
		w.want(404, 12, method, "/communities/com/members/ninguem/roles", w.owner.Token, roleID)
		w.want(404, 12, method, "/communities/com/members/fora/roles", w.owner.Token, roleID)
		w.want(403, 14, method, members, w.mod.Token, roleID)
		w.want(400, 5, method, members, w.owner.Token, M{"role_id": 999})
	}
	w.want(403, 14, "POST", members, admin.Token, M{"role_id": testenv.Role(t, w.db, w.c.ID, 2).ID})
	w.want(404, 5, "DELETE", members, w.owner.Token, roleID)
	w.want(204, 0, "POST", members, w.owner.Token, roleID)
	w.want(400, 5, "POST", members, w.owner.Token, roleID)
	w.want(204, 0, "DELETE", members, w.owner.Token, roleID)

	w.want(400, 5, "DELETE", "/communities/a_b/roles/1", w.owner.Token, nil)
	w.want(404, 5, "DELETE", base+"/x", w.owner.Token, nil)
	w.want(401, 1, "DELETE", one, "", nil)
	w.want(404, 9, "DELETE", "/communities/nada/roles/1", w.owner.Token, nil)
	w.want(403, 14, "DELETE", one, w.member.Token, nil)
	w.want(404, 5, "DELETE", base+"/"+str(ownerRole.ID), w.owner.Token, nil)
	w.want(403, 14, "DELETE", base+"/"+str(testenv.Role(t, w.db, w.c.ID, 2).ID), admin.Token, nil)
	w.want(204, 0, "DELETE", one, w.owner.Token, nil)
}

func TestModeration(t *testing.T) {
	w := newWorld(t)
	const base = "/communities/com/mod/user/"
	for _, action := range []string{"ban", "unban", "kick", "mute", "unmute"} {
		body := M{"reason": "x", "duration_minutes": 10}
		url := base + "membro/" + action
		if action != "unmute" {
			w.want(400, 5, "POST", "/communities/a_b/mod/user/membro/"+action, w.owner.Token, body)
			w.want(400, 5, "POST", url, w.owner.Token, "[")
			w.want(400, 5, "POST", url, w.owner.Token, with(body, "reason", strings.Repeat("a", 501)))
		}
		w.want(401, 1, "POST", url, "", body)
		w.want(404, 9, "POST", "/communities/nada/mod/user/membro/"+action, w.owner.Token, body)
		w.want(403, 14, "POST", url, w.member.Token, body)
		w.want(404, 1001, "POST", base+"ninguem/"+action, w.owner.Token, body)
		w.want(403, 14, "POST", base+"dona/"+action, w.mod.Token, body)
	}
	w.want(400, 5, "POST", base+"membro/mute", w.owner.Token, M{})

	muted := func() int64 { return w.count(&tables.CommunityMember{}, "muted_until > now()") }
	w.want(404, 1001, "POST", base+"membro/unmute", w.mod.Token, nil)
	w.want(404, 1001, "POST", base+"fora/mute", w.mod.Token, M{"duration_minutes": 1})
	w.want(204, 0, "POST", base+"membro/mute", w.mod.Token, M{"duration_minutes": 10})
	if muted() != 1 {
		t.Error("mute")
	}
	w.want(204, 0, "POST", base+"membro/unmute", w.mod.Token, nil)
	if muted() != 0 {
		t.Error("unmute")
	}
	w.want(204, 0, "POST", base+"membro/kick", w.mod.Token, M{"reason": "x"})
	w.want(404, 1001, "POST", base+"membro/kick", w.mod.Token, nil)

	w.want(204, 0, "POST", base+"membro/ban", w.mod.Token, M{"reason": "spam"})
	w.want(204, 0, "POST", base+"fora/ban", w.mod.Token, nil) // banir quem nem é membro
	bans := w.want(200, 0, "GET", "/communities/com/mod/bans", w.mod.Token, nil)
	if len(bans.List()) != 2 || !strings.Contains(string(bans.Raw), `"reason":"spam"`) {
		t.Error(string(bans.Raw))
	}
	w.want(403, 14, "POST", "/communities/com/join", w.member.Token, nil)
	w.want(204, 0, "POST", base+"membro/unban", w.mod.Token, nil)
	w.want(204, 0, "POST", "/communities/com/join", w.member.Token, nil)

	logs := w.want(200, 0, "GET", "/communities/com/audit-logs?limit=50", w.owner.Token, nil)
	if len(logs.List()) != 6 || str(field(logs.JSON, "0.author.username")) != "moder" {
		t.Error(len(logs.List()), string(logs.Raw))
	}
	for _, q := range []string{"?page=x", "?limit=0", "?limit=51", "?limit=x"} {
		w.want(400, 5, "GET", "/communities/com/audit-logs"+q, w.owner.Token, nil)
	}
	w.want(401, 1, "GET", "/communities/com/audit-logs", "", nil)
	w.want(404, 9, "GET", "/communities/nada/audit-logs", w.owner.Token, nil)
	w.want(403, 14, "GET", "/communities/com/audit-logs", w.member.Token, nil)
}

func TestJoinRequests(t *testing.T) {
	w := newWorld(t)
	w.private()
	other := testenv.NewAccount(t, w.db, "outra")
	w.want(204, 0, "POST", "/communities/com/join", w.out.Token, nil)
	w.want(204, 0, "POST", "/communities/com/join", other.Token, nil)

	const base = "/communities/com/mod/requests"
	for _, r := range [][2]string{{"GET", base}, {"GET", "/communities/com/mod/bans"}, {"POST", base + "/fora/approve"}, {"POST", base + "/fora/reject"}} {
		w.want(401, 1, r[0], r[1], "", nil)
		w.want(403, 14, r[0], r[1], w.member.Token, nil)
		w.want(404, 9, r[0], strings.Replace(r[1], "/com/", "/nada/", 1), w.mod.Token, nil)
	}
	if got := w.want(200, 0, "GET", base, w.mod.Token, nil); len(got.List()) != 2 || field(got.JSON, "0.requested_at") == nil {
		t.Error(string(got.Raw))
	}
	w.want(404, 1001, "POST", base+"/ninguem/approve", w.mod.Token, nil)
	w.want(404, 1001, "POST", base+"/membro/approve", w.mod.Token, nil)
	w.want(204, 0, "POST", base+"/fora/approve", w.mod.Token, nil)
	w.want(204, 0, "POST", base+"/outra/reject", w.mod.Token, nil)
	w.want(200, 0, "GET", "/communities/com", w.out.Token, nil)
	w.want(403, 12, "GET", "/communities/com", other.Token, nil)
}

func TestHideRestoreAndCommunityReports(t *testing.T) {
	w := newWorld(t)
	general := w.channel("geral")
	p := testenv.NewPost(t, w.db, w.member, "ruim", testenv.InChannel(general))
	owners := testenv.NewPost(t, w.db, w.owner, "da dona", testenv.InChannel(general))
	hide := "/communities/com/mod/post/" + str(p.ID)

	w.want(400, 5, "DELETE", "/communities/a_b/mod/post/1", w.mod.Token, nil)
	w.want(404, 11, "DELETE", "/communities/com/mod/post/x", w.mod.Token, nil)
	w.want(401, 1, "DELETE", hide, "", nil)
	w.want(404, 9, "DELETE", "/communities/nada/mod/post/1", w.mod.Token, nil)
	w.want(403, 14, "DELETE", hide, w.member.Token, nil)
	w.want(404, 11, "DELETE", "/communities/com/mod/post/999", w.mod.Token, nil)
	w.want(403, 14, "DELETE", "/communities/com/mod/post/"+str(owners.ID), w.mod.Token, nil)

	w.want(204, 0, "POST", "/posts/"+str(p.ID)+"/report", w.out.Token, M{"reason": "SPAM"})
	const reports = "/communities/com/mod/reports"
	w.want(401, 1, "GET", reports, "", nil)
	w.want(403, 14, "GET", reports, w.member.Token, nil)
	list := w.want(200, 0, "GET", reports, w.mod.Token, nil)
	if len(list.List()) != 1 || str(field(list.JSON, "0.reporter_id")) != "0" || str(field(list.JSON, "0.post.fragments.0.content")) != "ruim" {
		t.Fatal(string(list.Raw))
	}
	one := reports + "/" + str(field(list.JSON, "0.id"))
	handle := M{"status": "RESOLVED", "note": "ok"}
	w.want(404, 1001, "PATCH", reports+"/x", w.mod.Token, handle)
	w.want(400, 5, "PATCH", one, w.mod.Token, M{"status": "OPEN"})
	w.want(401, 1, "PATCH", one, "", handle)
	w.want(403, 14, "PATCH", one, w.member.Token, handle)
	w.want(204, 0, "PATCH", one, w.mod.Token, handle)
	w.want(404, 1001, "PATCH", one, w.mod.Token, handle)
	if got := w.want(200, 0, "GET", reports+"?status=resolved", w.mod.Token, nil); len(got.List()) != 1 {
		t.Error(string(got.Raw))
	}

	w.want(204, 0, "DELETE", hide, w.mod.Token, nil)
	w.want(404, 11, "GET", "/posts/"+str(p.ID), w.out.Token, nil)
	if got := w.want(200, 0, "GET", "/posts/"+str(p.ID), w.member.Token, nil); got.Obj()["removed"] != true {
		t.Error("autor sem a marca de removida:", string(got.Raw))
	}
	w.want(404, 11, "POST", hide+"x/restore", w.mod.Token, nil)
	w.want(401, 1, "POST", hide+"/restore", "", nil)
	w.want(404, 9, "POST", "/communities/nada/mod/post/1/restore", w.mod.Token, nil)
	w.want(403, 14, "POST", hide+"/restore", w.member.Token, nil)
	w.want(204, 0, "POST", hide+"/restore", w.mod.Token, nil)
	w.want(404, 11, "POST", hide+"/restore", w.mod.Token, nil)
	w.want(200, 0, "GET", "/posts/"+str(p.ID), w.member.Token, nil)
}

func TestEvents(t *testing.T) {
	w := newWorld(t)
	general := w.channel("geral")
	category := w.channel("Conversas")
	const create = "/communities/com/events"
	start := time.Now().Add(48 * time.Hour).UTC().Format(time.RFC3339)
	body := M{"title": "Encontro", "content": "desc", "location": "online", "starts_at": start, "channel_id": general.ID}

	w.want(400, 5, "POST", create, w.owner.Token, M{"title": "x"})
	w.want(400, 1003, "POST", create, w.owner.Token, with(body, "title", " "))
	w.want(400, 1003, "POST", create, w.owner.Token, with(body, "starts_at", "2000-01-01T00:00:00Z"))
	w.want(401, 1, "POST", create, "", body)
	w.want(404, 9, "POST", "/communities/nada/events", w.owner.Token, body)
	w.want(403, 14, "POST", create, w.member.Token, body)
	w.want(201, 0, "POST", create, w.owner.Token, with(body, "channel_id", nil)) // canal é opcional
	w.want(400, 1003, "POST", create, w.owner.Token, with(body, "channel_id", category.ID))
	res := w.want(201, 0, "POST", create, w.owner.Token, body)
	postID := str(field(res.JSON, "post.id"))
	eventID := str(field(res.JSON, "post.fragments.0.id"))
	att := "/events/" + eventID + "/attendees"

	for _, method := range []string{"POST", "DELETE"} {
		w.want(404, 1001, method, "/events/x/attendees", w.member.Token, nil)
		w.want(400, 5, method, att, w.member.Token, "[")
		w.want(401, 1, method, att, "", nil)
		w.want(404, 1001, method, "/events/999/attendees", w.member.Token, nil)
	}
	w.want(200, 0, "POST", att, w.member.Token, nil)
	got := w.want(200, 0, "POST", att, w.member.Token, nil)
	if str(got.Obj()["attendees"]) != "1" || got.Obj()["attending"] != true {
		t.Error(got.Obj())
	}

	patch := M{"title": "Novo", "content": "outra", "location": "praça", "starts_at": time.Now().Add(72 * time.Hour).UTC().Format(time.RFC3339)}
	one := "/events/" + eventID
	w.want(404, 1001, "PATCH", "/events/x", w.owner.Token, patch)
	w.want(400, 5, "PATCH", one, w.owner.Token, M{})
	w.want(401, 1, "PATCH", one, "", patch)
	w.want(404, 1001, "PATCH", "/events/999", w.owner.Token, patch)
	w.want(403, 14, "PATCH", one, w.member.Token, patch)
	w.want(400, 1003, "PATCH", one, w.owner.Token, M{"title": ""})
	upd := w.want(200, 0, "PATCH", one, w.owner.Token, patch)
	if str(field(upd.JSON, "event.title")) != "Novo" || str(field(upd.JSON, "event.location")) != "praça" {
		t.Error(string(upd.Raw))
	}
	if w.count(&tables.Notification{}, "type = ? AND profile_id = ?", db_enums.NotificationEventUpdated, w.member.Profile.ID) != 1 {
		t.Error("inscritos são avisados")
	}

	// Apagar um evento da comunidade exige gerenciar eventos.
	w.want(403, 14, "DELETE", "/posts/"+postID, w.member.Token, nil)

	got = w.want(200, 0, "DELETE", att, w.member.Token, nil)
	if str(got.Obj()["attendees"]) != "0" || got.Obj()["attending"] != false {
		t.Error(got.Obj())
	}
	if got := w.want(200, 0, "GET", "/communities/com/events", w.member.Token, nil); len(got.List()) == 0 {
		t.Error("eventos da comunidade:", string(got.Raw))
	}
	w.want(403, 14, "POST", one+"/start", w.member.Token, M{})
	w.want(200, 0, "POST", one+"/start", w.owner.Token, M{})
	w.want(400, 1002, "POST", one+"/start", w.owner.Token, M{})
	w.db.Model(&tables.PostFragment{}).Where("id = ?", eventID).Update("starts_at", time.Now().Add(-time.Hour))
	w.want(400, 1002, "POST", att, w.member.Token, nil)
	w.want(400, 1002, "PATCH", one, w.owner.Token, patch)
	w.want(200, 0, "DELETE", "/posts/"+postID, w.owner.Token, nil)

	// Evento fora de comunidade: só a autora edita.
	p := testenv.NewPost(t, w.db, w.member, "", testenv.WithEvent(time.Hour))
	mine := "/events/" + str(p.Fragments[0].ID)
	w.want(403, 12, "PATCH", mine, w.out.Token, M{"title": "x"})
	w.want(200, 0, "PATCH", mine, w.member.Token, M{"title": "x"})
}

func TestUpdateCommunity(t *testing.T) {
	w := newWorld(t)
	testenv.NewCommunity(t, w.db, w.owner, "outra", "")
	desc := M{"description": "nova"}
	w.want(401, 1, "PATCH", "/communities/com", "", desc)
	w.want(400, 5, "PATCH", "/communities/com", w.owner.Token, M{})
	w.want(400, 5, "PATCH", "/communities/com", w.owner.Token, M{"visibility": "X"})
	w.want(400, 5, "PATCH", "/communities/com", w.owner.Token, M{"name": "a_b"})
	w.want(400, 5, "PATCH", "/communities/com", w.owner.Token, M{"description": strings.Repeat("a", 701)})
	w.want(404, 9, "PATCH", "/communities/nada", w.owner.Token, desc)
	w.want(403, 14, "PATCH", "/communities/com", w.member.Token, desc)
	w.want(403, 14, "PATCH", "/communities/com", w.out.Token, desc)
	w.want(403, 1001, "PATCH", "/communities/com", w.owner.Token, M{"name": "Outra"})
	w.want(403, 1001, "PATCH", "/communities/com", w.owner.Token, M{"name": "search"})

	w.private()
	w.want(204, 0, "POST", "/communities/com/join", w.out.Token, nil)
	res := w.want(200, 0, "PATCH", "/communities/com", w.owner.Token, M{"name": "Nova", "description": "nova", "visibility": "PUBLIC"})
	if res.Str("name") != "Nova" || res.Str("description") != "nova" || res.Str("visibility") != "PUBLIC" {
		t.Error(string(res.Raw))
	}
	w.want(404, 9, "GET", "/communities/com", "", nil)
	got := w.want(200, 0, "GET", "/communities/nova", w.out.Token, nil)
	if got.Obj()["me"] == nil {
		t.Error(string(got.Raw))
	}
	var member tables.CommunityMember
	w.ok(w.db.Where("community_id = ? AND profile_id = ?", w.c.ID, w.out.Profile.ID).First(&member).Error)
	if member.Status != db_enums.CommunityMemberStatusTypeActive {
		t.Error("pedido pendente não foi aceito:", member.Status)
	}
	w.want(200, 0, "PATCH", "/communities/nova", w.owner.Token, M{"name": "NOVA", "description": ""})
}

func TestTransferCommunityOwnership(t *testing.T) {
	w := newWorld(t)
	pw := testenv.Password
	url := "/communities/com/transfer"

	w.want(401, 1, "POST", url, "", M{"password": pw, "username": "membro"})
	w.want(400, 5, "POST", url, w.owner.Token, M{"username": "membro"})
	w.want(401, 1002, "POST", url, w.owner.Token, M{"password": "errada", "username": "membro"})
	w.want(403, 14, "POST", url, w.mod.Token, M{"password": pw, "username": "membro"})
	w.want(400, 1001, "POST", url, w.owner.Token, M{"password": pw, "username": "dona"})
	w.want(400, 1001, "POST", url, w.owner.Token, M{"password": pw, "username": "fora"})
	w.want(400, 1001, "POST", url, w.owner.Token, M{"password": pw, "username": "nada"})
	w.want(403, 1001, "POST", "/communities/com/leave", w.owner.Token, nil)

	w.want(204, 0, "POST", url, w.owner.Token, M{"password": pw, "username": "membro"})
	var ownerID uint64
	w.ok(w.db.Raw("SELECT owner_id FROM communities WHERE id = ?", w.c.ID).Scan(&ownerID).Error)
	if ownerID != w.member.Profile.ID {
		t.Error("dono não mudou")
	}
	if w.count(&tables.CommunityMemberRole{}, "community_id = ? AND community_role_id IN (SELECT id FROM community_roles WHERE community_id = ? AND position = 0)", w.c.ID, w.c.ID) != 1 {
		t.Error("o cargo de dono deve ter um só portador")
	}
	if w.count(&tables.CommunityMemberRole{}, "community_id = ? AND profile_id = ? AND community_role_id IN (SELECT id FROM community_roles WHERE community_id = ? AND position = 0)", w.c.ID, w.owner.Profile.ID, w.c.ID) != 0 {
		t.Error("o antigo dono manteve o cargo")
	}
	w.want(403, 14, "POST", url, w.owner.Token, M{"password": pw, "username": "moder"})
	w.want(403, 14, "DELETE", "/communities/com", w.owner.Token, M{"password": pw})
	w.want(204, 0, "POST", "/communities/com/leave", w.owner.Token, nil)
	w.want(403, 1001, "POST", "/communities/com/leave", w.member.Token, nil)
	w.want(204, 0, "DELETE", "/communities/com", w.member.Token, M{"password": pw})
}
