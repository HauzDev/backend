package db_helpers_test

import (
	"testing"

	h "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

// A rolagem fica no banco: as páginas seguintes não repetem o que já saiu, e começar outra (page=0) zera.
func TestFeedScrollPersistsInDatabase(t *testing.T) {
	conn := testenv.DB(t)
	me := testenv.NewAccount(t, conn, "eu")
	author := testenv.NewAccount(t, conn, "autora")
	blocked := testenv.NewAccount(t, conn, "bloqueada")
	private := testenv.NewAccount(t, conn, "privada")
	testenv.Follow(t, conn, me, author)
	for i := 0; i < 5; i++ {
		testenv.NewPost(t, conn, author, "post")
	}
	testenv.NewPost(t, conn, blocked, "de bloqueada")
	testenv.NewPost(t, conn, private, "de privada")
	conn.Model(&tables.Profile{}).Where("id = ?", private.Profile.ID).Update("is_private", true)
	testenv.Block(t, conn, me, blocked)

	page := func(n int) []tables.Post {
		scroll, err := h.OpenFeedScroll(me.Profile.ID, "home:", n, conn)
		if err != nil {
			t.Fatal(err)
		}
		got, err := h.BuildFeedTab(me.Profile.ID, "", 2, scroll, conn)
		if err != nil {
			t.Fatal(err)
		}
		return *got
	}
	seen := map[uint64]bool{}
	for n := 0; n < 3; n++ {
		for _, p := range page(n) {
			if seen[p.ID] {
				t.Fatalf("a página %d repetiu a postagem %d", n, p.ID)
			}
			seen[p.ID] = true
			if p.ProfileID == blocked.Profile.ID || p.ProfileID == private.Profile.ID {
				t.Fatalf("postagem que o perfil não pode ver (autor %d)", p.ProfileID)
			}
			if len(p.Fragments) == 0 || p.Profile.ID == 0 {
				t.Fatal("postagem entregue sem os dados completos")
			}
		}
	}
	var stored int64
	conn.Model(&tables.FeedServed{}).Where("profile_id = ?", me.Profile.ID).Count(&stored)
	if stored < int64(len(seen)) {
		t.Fatalf("%d linhas gravadas para %d postagens entregues", stored, len(seen))
	}
	if _, err := h.OpenFeedScroll(me.Profile.ID, "home:", 0, conn); err != nil {
		t.Fatal(err)
	}
	conn.Model(&tables.FeedServed{}).Where("profile_id = ?", me.Profile.ID).Count(&stored)
	if stored != 0 {
		t.Fatalf("page=0 deixou %d linhas", stored)
	}
}
