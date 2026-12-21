package routes_test

import (
	"testing"

	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/internal/testenv"
)

func TestAdminSeesAndManagesEverything(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	other := testenv.NewAccount(t, e.db, "bia")
	mod := e.staff("modera", db_enums.UserRoleModerator)
	adm := e.staff("chefe", db_enums.UserRoleAdmin)
	com := testenv.NewCommunity(t, e.db, a, "secreta", db_enums.CommunityVisibilityTypePrivate)
	ch := testenv.Channel(t, e.db, com.ID, "geral")
	post := testenv.NewPost(t, e.db, a, "oi", testenv.InChannel(ch))
	org := testenv.NewOrg(t, e.db, a, "empresa")
	orgURL := "/organizations/" + str(org.Organization.ID)

	for _, u := range []*testenv.Account{other, mod} {
		e.want(403, 0, "GET", "/communities/secreta", u.Token, nil)
		e.want(403, 0, "GET", orgURL, u.Token, nil)
	}
	for _, url := range []string{"/communities/secreta", "/communities/secreta/members", "/communities/secreta/roles",
		"/communities/secreta/audit-logs", "/communities/secreta/mod/bans", "/communities/secreta/feed",
		orgURL, orgURL + "/members", "/organizations/audit-logs?organization_id=" + str(org.Organization.ID)} {
		e.want(200, 0, "GET", url, adm.Token, nil)
	}
	if got := e.want(200, 0, "GET", "/communities/secreta/channels", adm.Token, nil); len(got.List()) == 0 {
		t.Error("admin sem canais")
	}
	e.want(200, 0, "GET", "/communities/secreta/channels/"+str(ch.ID), adm.Token, nil)
	e.want(200, 0, "GET", "/posts/"+str(post.ID), adm.Token, nil)
	e.want(200, 0, "PATCH", "/user/profile", adm.Token, M{"organization_id": org.Organization.ID, "name": "Novo"})

	password := M{"password": testenv.Password}

	// Suspensão de comunidade.
	url := "/moderation/communities/secreta/suspension"
	e.want(403, 17, "PUT", url, mod.Token, M{"reason": "x"})
	e.want(204, 0, "PUT", url, adm.Token, M{"reason": "x"})
	e.want(403, 0, "GET", "/communities/secreta", a.Token, nil)
	e.want(403, 18, "DELETE", "/communities/secreta", a.Token, password)
	e.want(200, 0, "GET", "/communities/secreta", adm.Token, nil)
	if got := e.want(200, 0, "GET", "/communities/search?q=secreta", a.Token, nil); len(got.List()) != 0 {
		t.Error(string(got.Raw))
	}
	e.want(200, 0, "GET", "/moderation/communities", adm.Token, nil)
	e.want(204, 0, "DELETE", url, adm.Token, M{"reason": "x"})
	e.want(200, 0, "GET", "/communities/secreta", a.Token, nil)

	// Suspensão de organização.
	url = "/moderation/organizations/" + str(org.Organization.ID) + "/suspension"
	e.want(200, 0, "GET", "/moderation/organizations", adm.Token, nil)
	e.want(204, 0, "PUT", url, adm.Token, M{"reason": "x", "duration_minutes": 60})
	e.want(403, 18, "PATCH", "/user/profile", a.Token, M{"organization_id": org.Organization.ID, "name": "Outro"})
	e.want(403, 18, "DELETE", orgURL, a.Token, password)
	e.want(404, 0, "GET", "/profiles/empresa", other.Token, nil)
	e.want(200, 0, "GET", "/profiles/empresa", a.Token, nil)
	e.want(204, 0, "DELETE", url, adm.Token, M{"reason": "x"})
	e.want(200, 0, "GET", "/profiles/empresa", other.Token, nil)

	e.want(204, 0, "DELETE", "/communities/secreta", adm.Token, password)
	e.want(204, 0, "DELETE", orgURL, adm.Token, password)
}
