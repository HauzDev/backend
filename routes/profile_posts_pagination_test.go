package routes_test

import (
	"encoding/json"
	"testing"

	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/internal/testenv"
)

// Os itens ocultos mais recentes não podem esvaziar a página nem deslocar a paginação.
func TestProfilePostsPaginationSkipsHidden(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	for i := 0; i < 25; i++ {
		testenv.NewPost(t, e.db, a, "visivel")
	}
	com := testenv.NewCommunity(t, e.db, a, "secreta", db_enums.CommunityVisibilityTypePrivate)
	ch := testenv.Channel(t, e.db, com.ID, "geral")
	for i := 0; i < 25; i++ {
		testenv.NewPost(t, e.db, a, "oculto", testenv.InChannel(ch))
	}
	count := func(path string) int {
		var out []json.RawMessage
		if err := json.Unmarshal(e.want(200, 0, "GET", path, b.Token, nil).Raw, &out); err != nil {
			t.Fatal(err)
		}
		return len(out)
	}
	if n := count("/profiles/ana/posts?limit=10"); n != 10 {
		t.Errorf("página 0: %d", n)
	}
	if n := count("/profiles/ana/posts?limit=10&page=2"); n != 5 {
		t.Errorf("página 2: %d", n)
	}
	if n := count("/profiles/ana/posts?limit=10&page=3"); n != 0 {
		t.Errorf("página 3: %d", n)
	}
}
