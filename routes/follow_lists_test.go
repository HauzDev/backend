package routes_test

import (
	"testing"

	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestFollowListsAndCounts(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	c := testenv.NewAccount(t, e.db, "caio")
	e.want(200, 0, "POST", "/profiles/ana/follow", b.Token, nil)
	e.want(200, 0, "POST", "/profiles/ana/follow", c.Token, nil)

	got := e.want(200, 0, "GET", "/profiles/ana", b.Token, nil)
	if str(field(got.JSON, "followers_count")) != "2" || str(field(got.JSON, "following_count")) != "0" {
		t.Error(string(got.Raw))
	}
	if got = e.want(200, 0, "GET", "/user/profile", b.Token, nil); str(field(got.JSON, "following_count")) != "1" {
		t.Error(string(got.Raw))
	}

	first := e.want(200, 0, "GET", "/profiles/ana/followers?limit=1", b.Token, nil)
	second := e.want(200, 0, "GET", "/profiles/ana/followers?limit=1&page=1", b.Token, nil)
	if len(first.List()) != 1 || len(second.List()) != 1 || str(field(first.JSON, "0.username")) == str(field(second.JSON, "0.username")) {
		t.Error(string(first.Raw), string(second.Raw))
	}
	got = e.want(200, 0, "GET", "/profiles/bia/follows", a.Token, nil)
	if len(got.List()) != 1 || str(field(got.JSON, "0.username")) != "ana" {
		t.Error(string(got.Raw))
	}
	e.ok(e.db.Model(&tables.Profile{}).Where("username = ?", "caio").Update("name", "Zé Silva").Error)
	for q, n := range map[string]int{"BI": 1, "silva": 1, "nada": 0, "%25": 0, "_": 0} {
		if got = e.want(200, 0, "GET", "/profiles/ana/followers?q="+q, a.Token, nil); len(got.List()) != n {
			t.Error("busca", q, string(got.Raw))
		}
	}
	e.want(401, 1, "GET", "/profiles/ana/followers", "", nil)
	e.want(404, 1001, "GET", "/profiles/nada/follows", a.Token, nil)

	testenv.Block(t, e.db, b, c)
	if got = e.want(200, 0, "GET", "/profiles/ana/followers", b.Token, nil); len(got.List()) != 1 {
		t.Error("bloqueado na lista:", string(got.Raw))
	}

	e.ok(e.db.Model(&tables.Profile{}).Where("username = ?", "ana").Update("hide_follow_relations", true).Error)
	e.want(403, 1002, "GET", "/profiles/ana/followers", b.Token, nil)
	e.want(200, 0, "GET", "/profiles/ana/followers", a.Token, nil)
}
