package routes_test

import (
	"testing"

	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/internal/testenv"
)

func TestPrivateCommunityPostsAreHidden(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	adm := e.staff("chefe", db_enums.UserRoleAdmin)
	com := testenv.NewCommunity(t, e.db, a, "secreta", db_enums.CommunityVisibilityTypePrivate)
	post := testenv.NewPost(t, e.db, a, "segredo", testenv.InChannel(testenv.Channel(t, e.db, com.ID, "geral")))
	url := "/posts/" + str(post.ID)

	e.want(404, 11, "GET", url, b.Token, nil)
	e.want(404, 11, "GET", url+"/comments", b.Token, nil)
	e.want(200, 0, "GET", url, a.Token, nil)
	e.want(200, 0, "GET", url, adm.Token, nil)

	testenv.Join(t, e.db, com.ID, b)
	e.want(200, 0, "GET", url, b.Token, nil)
}
