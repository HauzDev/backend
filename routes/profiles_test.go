package routes_test

import (
	"strings"
	"testing"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestPublicProfileAndXP(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	if got := e.want(200, 0, "GET", "/profiles/ANA", "", nil); got.Str("username") != "ana" || strings.Contains(string(got.Raw), a.User.Email) {
		t.Error(string(got.Raw))
	}
	e.want(400, 1001, "GET", "/profiles/a!", "", nil)
	e.want(404, 1001, "GET", "/profiles/ninguem", "", nil)
	testenv.Block(t, e.db, a, b)
	if got := e.want(200, 0, "GET", "/profiles/ana", b.Token, nil); !(got.Obj()["blocks_you"] == true) || (got.Obj()["blocked_by_you"] == true) {
		t.Error(string(got.Raw))
	}
	if got := e.want(200, 0, "GET", "/profiles/bia", a.Token, nil); (got.Obj()["blocks_you"] == true) || !(got.Obj()["blocked_by_you"] == true) {
		t.Error(string(got.Raw))
	}

	e.want(401, 1, "GET", "/profiles/ana/xp", "", nil)
	e.want(404, 1001, "GET", "/profiles/ninguem/xp", a.Token, nil)
	e.want(200, 0, "GET", "/profiles/bia/xp", a.Token, nil)
}

func TestFollowAndRelations(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	c := testenv.NewAccount(t, e.db, "caio")
	for _, r := range [][2]string{
		{"POST", "/profiles/bia/follow"}, {"DELETE", "/profiles/bia/follow"}, {"POST", "/profiles/bia/best-friend"}, {"DELETE", "/profiles/bia/best-friend"},
		{"GET", "/profiles/bia/following"}, {"GET", "/profiles/bia/following/ana"}, {"POST", "/profiles/bia/follow-requests/ana/accept"},
	} {
		e.want(401, 1, r[0], r[1], "", nil)
	}
	for _, method := range []string{"POST", "DELETE"} {
		for _, action := range []string{"follow", "best-friend"} {
			e.want(404, 1001, method, "/profiles/ninguem/"+action, a.Token, nil)
			e.want(400, 5, method, "/profiles/ana/"+action, a.Token, nil)
			e.want(400, 5, method, "/profiles/bia/"+action, a.Token, "[")
		}
	}

	e.want(403, 5, "POST", "/profiles/bia/best-friend", a.Token, nil) // não são amigos
	if got := e.want(200, 0, "POST", "/profiles/bia/follow", a.Token, nil); got.Str("status") != "accepted" {
		t.Error(got.Obj())
	}
	e.want(200, 0, "POST", "/profiles/ana/follow", b.Token, nil)
	e.want(200, 0, "POST", "/profiles/bia/best-friend", a.Token, nil)
	me := e.want(200, 0, "GET", "/profiles/bia/following", a.Token, nil)
	if me.Str("you_follow") != "accepted" || me.Obj()["friends"] != true || me.Obj()["you_marked_best"] != true || me.Obj()["best_friends"] != false {
		t.Error(me.Obj())
	}
	e.want(200, 0, "POST", "/profiles/ana/best-friend", b.Token, nil)
	rel := e.want(200, 0, "GET", "/profiles/ana/following/bia", c.Token, nil)
	if rel.Obj()["friends"] != true || rel.Obj()["best_friends"] != true || rel.Obj()["follows"] != true || rel.Obj()["followed_by"] != true {
		t.Error(rel.Obj())
	}
	e.want(200, 0, "DELETE", "/profiles/bia/best-friend", a.Token, nil)
	if e.count(&tables.ProfileFollow{}, "is_best_friend") != 1 {
		t.Error("desmarcar")
	}

	e.want(404, 1001, "GET", "/profiles/ninguem/following", a.Token, nil)
	e.want(400, 5, "GET", "/profiles/ana/following", a.Token, nil)
	e.want(400, 5, "GET", "/profiles/bia/following?organization_id=x", a.Token, nil)
	e.want(400, 5, "GET", "/profiles/bia/following/ana?organization_id=x", a.Token, nil)
	e.want(404, 1001, "GET", "/profiles/ana/following/ninguem", a.Token, nil)
	e.want(400, 5, "GET", "/profiles/ana/following/ANA", a.Token, nil)
	e.db.Model(&b.Profile).Update("hide_follow_relations", true)
	e.want(403, 1002, "GET", "/profiles/ana/following/bia", c.Token, nil)
	e.want(200, 0, "GET", "/profiles/ana/following/bia", b.Token, nil) // o próprio sempre vê

	// Deixar de seguir desfaz o melhor amigo do outro lado.
	got := e.want(200, 0, "DELETE", "/profiles/bia/follow", a.Token, nil)
	if got.Obj()["status"] != nil || e.count(&tables.ProfileFollow{}, "is_best_friend") != 0 || e.count(&tables.ProfileFollow{}, "true") != 1 {
		t.Error("unfollow")
	}
}

func TestPrivateProfileFollowRequests(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	e.db.Model(&b.Profile).Update("is_private", true)
	if got := e.want(200, 0, "POST", "/profiles/bia/follow", a.Token, nil); got.Str("status") != "pending" {
		t.Error(got.Obj())
	}
	e.want(403, 1002, "GET", "/profiles/bia/following/ana", a.Token, nil)
	const accept = "/profiles/bia/follow-requests/ana/accept"
	e.want(400, 5, "POST", accept, b.Token, "[")
	e.want(403, 12, "POST", accept, a.Token, nil)
	e.want(404, 1001, "POST", "/profiles/x1x/follow-requests/ana/accept", b.Token, nil)
	e.want(404, 1001, "POST", "/profiles/bia/follow-requests/ninguem/accept", b.Token, nil)
	e.want(200, 0, "POST", accept, b.Token, nil)
	e.want(404, 1001, "POST", accept, b.Token, nil)
}

func TestFollowAgainKeepsAcceptedStatus(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	testenv.Follow(t, e.db, a, b)
	e.db.Model(&b.Profile).Update("is_private", true)
	res := e.do("POST", "/profiles/bia/follow", a.Token, nil)
	if res.Status != 200 || res.Str("status") != "accepted" {
		testenv.Bug(t, "follow.go: seguir de novo um perfil privado que já aceitou volta o pedido para 'pending' (resposta "+string(res.Raw)+")")
	}
}

func TestFollowAgainBestFriendOfPrivateProfile(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	testenv.Befriend(t, e.db, a, b)
	e.db.Model(&tables.ProfileFollow{}).Where("follower_id = ?", a.Profile.ID).Update("is_best_friend", true)
	e.db.Model(&b.Profile).Update("is_private", true)
	if res := e.do("POST", "/profiles/bia/follow", a.Token, nil); res.Status >= 500 {
		testenv.Bug(t, "follow.go: seguir de novo um melhor amigo com perfil privado viola a constraint e responde 500")
	}
}

func TestBlockAndReportProfile(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	testenv.Befriend(t, e.db, a, b)
	e.want(401, 1, "POST", "/profiles/bia/block", "", nil)
	e.want(401, 1, "DELETE", "/profiles/bia/block", "", nil)
	e.want(400, 5, "POST", "/profiles/bia/block", a.Token, "[")
	e.want(404, 1001, "POST", "/profiles/ninguem/block", a.Token, nil)
	e.want(400, 5, "POST", "/profiles/ana/block", a.Token, nil)
	e.want(204, 0, "POST", "/profiles/bia/block", a.Token, nil)
	e.want(204, 0, "POST", "/profiles/bia/block", a.Token, nil)
	if e.count(&tables.ProfileFollow{}, "true") != 0 || e.count(&tables.ProfileBlock{}, "true") != 1 {
		t.Error("bloquear desfaz os seguimentos")
	}
	e.want(403, 12, "POST", "/profiles/ana/follow", b.Token, nil)
	e.want(204, 0, "DELETE", "/profiles/bia/block", a.Token, nil)
	e.want(200, 0, "POST", "/profiles/ana/follow", b.Token, nil)

	report := M{"reason": "SPAM", "details": "x"}
	e.want(400, 5, "POST", "/profiles/bia/report", a.Token, M{"reason": "nada"})
	e.want(400, 5, "POST", "/profiles/bia/report", a.Token, M{"reason": "SPAM", "details": strings.Repeat("a", 1001)})
	e.want(401, 1, "POST", "/profiles/bia/report", "", report)
	e.want(404, 1001, "POST", "/profiles/ninguem/report", a.Token, report)
	e.want(400, 5, "POST", "/profiles/ana/report", a.Token, report)
	e.want(204, 0, "POST", "/profiles/bia/report", a.Token, report)
	e.want(409, 1002, "POST", "/profiles/bia/report", a.Token, report)
}

func TestAcknowledgments(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	c := testenv.NewAccount(t, e.db, "caio")
	const path = "/profiles/bia/acknowledgments"
	msg := M{"message": " obrigada "}
	e.want(400, 5, "POST", path, a.Token, M{})
	e.want(400, 5, "POST", path, a.Token, M{"message": "   "})
	e.want(400, 5, "POST", path, a.Token, M{"message": strings.Repeat("a", 501)})
	e.want(401, 1, "POST", path, "", msg)
	e.want(404, 1001, "POST", "/profiles/ninguem/acknowledgments", a.Token, msg)
	e.want(400, 5, "POST", path, b.Token, msg)
	e.want(403, 1003, "POST", path, a.Token, msg) // não são amigos
	testenv.Befriend(t, e.db, a, b)
	res := e.want(201, 0, "POST", path, a.Token, msg)
	id := str(res.Obj()["id"])
	if res.Str("message") != "obrigada" || str(field(res.JSON, "sender.username")) != "ana" {
		t.Error(string(res.Raw))
	}
	if e.count(&tables.Notification{}, "type = ?", db_enums.NotificationAcknowledgment) != 1 {
		t.Error("notificação")
	}

	comment := M{"content": "de nada"}
	url := path + "/" + id + "/comment"
	e.want(400, 5, "POST", url, b.Token, M{})
	e.want(400, 5, "POST", url, b.Token, M{"content": " "})
	e.want(404, 1004, "POST", path+"/x/comment", b.Token, comment)
	e.want(401, 1, "POST", url, "", comment)
	e.want(404, 1001, "POST", "/profiles/ninguem/acknowledgments/"+id+"/comment", b.Token, comment)
	e.want(404, 1004, "POST", url, b.Token, comment) // ainda não aprovado
	e.want(200, 0, "PATCH", "/user/profile/acknowledgments/"+id+"/approve", b.Token, nil)
	e.want(201, 0, "POST", url, b.Token, comment)
	e.want(201, 0, "POST", url, a.Token, comment)
	e.want(403, 1003, "POST", url, c.Token, comment)

	e.want(401, 1, "GET", path, "", nil)
	e.want(404, 1001, "GET", "/profiles/ninguem/acknowledgments", a.Token, nil)
	list := e.want(200, 0, "GET", path, c.Token, nil)
	if len(list.List()) != 1 || str(field(list.JSON, "0.comments.0.author.username")) != "bia" {
		t.Error(string(list.Raw))
	}
	e.db.Model(&b.Profile).Update("is_private", true)
	e.want(403, 1002, "GET", path, c.Token, nil)
}
