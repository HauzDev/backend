package routes_test

import (
	"strconv"
	"testing"

	"hauz.dev/api/internal/testenv"
)

func TestGroupedNotifications(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	p := testenv.NewPost(t, e.db, a, "oi")
	like := func(name string) {
		e.want(201, 0, "POST", "/posts/"+str(p.ID)+"/like", testenv.NewAccount(t, e.db, name).Token, M{"type": "UPVOTE"})
	}
	list := func(unread string, counts ...int) {
		t.Helper()
		res := e.want(200, 0, "GET", "/user/me/notifications", a.Token, nil).Obj()
		items := res["notifications"].([]any)
		if str(res["unread"]) != unread || len(items) != len(counts) {
			t.Fatal(res)
		}
		for i, want := range counts {
			item := items[i].(map[string]any)
			got := 0
			if item["count"] != nil {
				got, _ = strconv.Atoi(str(item["count"]))
			}
			actors, _ := item["actors"].([]any)
			if got != want || len(actors) != min(want, 3) {
				t.Error(item)
			}
		}
	}
	for _, name := range []string{"bia", "caio", "duda", "edu"} {
		like(name)
	}
	list("1", 4)
	e.want(204, 0, "POST", "/user/me/notifications/read", a.Token, M{})
	like("fabi")
	like("gabi")
	list("1", 2, 4) // só o que chegou depois da leitura
}
