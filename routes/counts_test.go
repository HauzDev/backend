package routes_test

import (
	"testing"

	"hauz.dev/api/internal/testenv"
)

func TestPostCounts(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	c := testenv.NewAccount(t, e.db, "caio")
	res := e.want(201, 0, "POST", "/posts", a.Token, data(text("olá")))
	id := str(field(res.JSON, "post.id"))
	url := "/posts/" + id
	for _, token := range []string{b.Token, b.Token, c.Token} {
		e.want(201, 0, "POST", "/posts", token, with(data(text("oi")), "parent_id", mustUint(e, id)))
	}
	e.want(201, 0, "POST", url+"/repost", b.Token, nil)

	check := func(token, comments, reposts string) {
		t.Helper()
		got := e.want(200, 0, "GET", url, token, nil)
		if str(field(got.JSON, "comment_count")) != comments || str(field(got.JSON, "repost_count")) != reposts {
			t.Error(string(got.Raw))
		}
	}
	check(a.Token, "3", "1")
	// Quem bloqueou não conta os comentários do bloqueado.
	e.want(204, 0, "POST", "/profiles/bia/block", c.Token, nil)
	check(c.Token, "1", "1")
	check(a.Token, "3", "1")
}
