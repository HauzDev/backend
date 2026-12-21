package routes_test

import (
	"slices"
	"testing"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/internal/testenv"
)

func TestSearch(t *testing.T) {
	e := setup(t)
	viewer := testenv.NewAccount(t, e.db, "buscador")
	open := testenv.NewAccount(t, e.db, "aberta_busca")
	blocked := testenv.NewAccount(t, e.db, "bloqueada_busca")
	closed := testenv.NewAccount(t, e.db, "fechada_busca")
	e.ok(e.db.Model(&closed.Profile).Update("is_private", true).Error)
	testenv.Block(t, e.db, blocked, viewer)
	secret := testenv.NewCommunity(t, e.db, open, "Secreta", db_enums.CommunityVisibilityTypePrivate)

	visible := testenv.NewPost(t, e.db, open, "Agulha no palheiro")
	testenv.NewPost(t, e.db, closed, "agulha privada")
	testenv.NewPost(t, e.db, blocked, "agulha bloqueada")
	testenv.NewPost(t, e.db, open, "agulha na comunidade", testenv.InChannel(testenv.Channel(t, e.db, secret.ID, "geral")))
	reply := testenv.NewPost(t, e.db, open, "agulha comentada", testenv.ReplyTo(visible))

	posts, err := db_helpers.SearchPosts(&viewer.Profile, db_helpers.SearchScope{Query: "agulha"}, 20, e.db)
	e.ok(err)
	// A dona da comunidade privada é a autora: quem busca não é membro.
	if len(posts) != 1 || posts[0].ID != visible.ID {
		t.Error("postagens:", posts)
	}
	comments, err := db_helpers.SearchComments(&viewer.Profile, db_helpers.SearchScope{Query: "AGULHA"}, 20, e.db)
	e.ok(err)
	if len(comments) != 1 || comments[0].ID != reply.ID {
		t.Error("comentários:", comments)
	}
	scoped, err := db_helpers.SearchPosts(&viewer.Profile, db_helpers.SearchScope{Query: "agulha", Community: "secreta"}, 20, e.db)
	e.ok(err)
	if len(scoped) != 0 {
		t.Error("comunidade privada:", scoped)
	}
	profiles, err := db_helpers.SearchProfiles(viewer.Profile.ID, "_busca", 20, e.db)
	e.ok(err)
	var names []string
	for _, p := range profiles {
		names = append(names, p.Username)
	}
	if !slices.Equal(names, []string{"aberta_busca", "fechada_busca"}) {
		t.Error("perfis:", names)
	}

	token := viewer.Token
	for _, path := range []string{"/search/posts", "/search/comments", "/search/profiles"} {
		e.want(200, 0, "GET", path+"?q=agulha", token, nil)
		e.want(400, 5, "GET", path, token, nil)
		e.want(401, 1, "GET", path+"?q=agulha", "", nil)
	}
	e.want(400, 5, "GET", "/search/posts?q=agulha&channel=x", token, nil)
}
