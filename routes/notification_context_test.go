package routes_test

import (
	"strings"
	"testing"

	"hauz.dev/api/internal/testenv"
)

func TestNotificationExcerpt(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	p := testenv.NewPost(t, e.db, a, "## **oi** [site](https://x.dev) "+strings.Repeat("á", 200))
	e.want(201, 0, "POST", "/posts/"+str(p.ID)+"/like", b.Token, M{"type": "UPVOTE"})
	first := func() map[string]any {
		res := e.want(200, 0, "GET", "/user/me/notifications", a.Token, nil).Obj()
		return res["notifications"].([]any)[0].(map[string]any)
	}
	got, _ := first()["excerpt"].(string)
	if !strings.HasPrefix(got, "oi site á") || !strings.HasSuffix(got, "…") || len([]rune(got)) != 140 {
		t.Fatalf("trecho: %q", got)
	}
	// Apagada pelo autor, o trecho some junto.
	if err := e.db.Model(p).Update("deleted", true).Error; err != nil {
		t.Fatal(err)
	}
	if item := first(); item["excerpt"] != nil {
		t.Fatal(item)
	}
}
