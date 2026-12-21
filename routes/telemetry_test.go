package routes_test

import (
	"testing"

	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestTelemetry(t *testing.T) {
	e := setup(t)
	ana := testenv.NewAccount(t, e.db, "ana")
	bia := testenv.NewAccount(t, e.db, "bia")
	post := testenv.NewPost(t, e.db, bia, "oi")
	path := "/posts/" + str(post.ID)
	count := func(kind string) int64 {
		return e.count(&tables.InterestEvent{}, "profile_id = ? AND kind = ?", ana.Profile.ID, kind)
	}
	expect := func(kind string, n int64) {
		t.Helper()
		if got := count(kind); got != n {
			t.Errorf("%s: %d (esperado %d)", kind, got, n)
		}
	}

	e.want(200, 0, "GET", path, ana.Token, nil)
	e.want(200, 0, "GET", path, ana.Token, nil)
	expect("post_open", 1)
	e.want(201, 0, "POST", path+"/like", ana.Token, M{"type": "UPVOTE"})
	expect("like", 1)
	e.want(201, 0, "PATCH", path+"/like", ana.Token, M{"type": "DOWNVOTE"})
	expect("like", 0)
	expect("dislike", 1)
	e.want(201, 0, "DELETE", path+"/like", ana.Token, M{})
	expect("dislike", 0)
	e.want(201, 0, "POST", "/posts", ana.Token, M{"parent_id": post.ID, "data": []M{{"type": "text", "content": "legal"}}})
	expect("comment", 1)
	e.want(200, 0, "POST", "/profiles/bia/follow", ana.Token, nil)
	expect("follow", 1)

	// Falhas e a própria postagem não contam.
	e.want(404, 0, "GET", "/posts/1", ana.Token, nil)
	e.want(200, 0, "GET", path, bia.Token, nil)
	if n := e.count(&tables.InterestEvent{}, "profile_id = ?", bia.Profile.ID); n != 0 {
		t.Errorf("próprio post gerou %d sinais", n)
	}

	res := e.want(200, 0, "GET", "/user/me/interests", ana.Token, nil)
	if field(res.JSON, "authors.0.name") != "bia" {
		t.Errorf("resumo: %s", res.Raw)
	}

	e.want(204, 0, "DELETE", "/user/profile/history", ana.Token, nil)
	expect("post_open", 0)

	// Bloquear troca tudo sobre o perfil por um sinal negativo.
	e.want(204, 0, "POST", "/profiles/bia/block", ana.Token, nil)
	expect("block", 1)
	expect("follow", 0)
	expect("comment", 0)
	e.want(204, 0, "DELETE", "/profiles/bia/block", ana.Token, nil)
	expect("block", 0)

	// Cada flag apaga e para só o que é dela; o que a plataforma já salva continua.
	e.want(200, 0, "GET", path, ana.Token, nil)
	e.want(201, 0, "POST", path+"/like", ana.Token, M{"type": "UPVOTE"})
	res = e.want(200, 0, "PATCH", "/user/me/privacy", ana.Token, M{"telemetry_post_opens": false, "telemetry_profile_views": false})
	if field(res.JSON, "telemetry_post_opens") != false || field(res.JSON, "telemetry_comment_opens") != true {
		t.Errorf("flags: %s", res.Raw)
	}
	expect("post_open", 0)
	expect("like", 1)
	e.want(200, 0, "GET", path, ana.Token, nil)
	expect("post_open", 0)
	e.want(200, 0, "GET", "/profiles/bia", ana.Token, nil)
	expect("profile_view", 0)
	e.want(200, 0, "GET", path+"/comments", ana.Token, nil)
	expect("comments_open", 1)
	e.want(204, 0, "DELETE", "/user/me/interests", ana.Token, nil)
}
