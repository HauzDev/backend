package routes_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestCreateAndReadProfile(t *testing.T) {
	e := setup(t)
	invite := testenv.NewInvite(t, e.db, nil, nil)
	e.want(201, 0, "POST", "/user/account/register", "", M{"email": "n@teste.dev", "password": testenv.Password, "terms_accepted": true, "invite_code": invite.Code})
	e.db.Model(&tables.User{}).Where("email = ?", "n@teste.dev").Update("email_verified", true)
	token := sessionCookie(e.want(201, 0, "POST", "/user/account/login", "", M{"email": "n@teste.dev", "password": testenv.Password}))
	testenv.NewAccount(t, e.db, "ocupado")

	e.want(401, 1, "GET", "/user/profile", "", nil)
	e.want(403, 7, "GET", "/user/profile", token, nil)
	e.want(403, 7, "GET", "/feed", token, nil)
	const path = "/user/profile"
	e.want(400, 5, "POST", path, token, M{"username": "a b"})
	e.want(400, 5, "POST", path, token, M{"username": "admin"})
	e.want(400, 5, "POST", path, token, M{"username": strings.Repeat("a", 22)})
	e.want(401, 1, "POST", path, "", M{"username": "novata"})
	e.want(400, 1002, "POST", path, token, M{"username": "OCUPADO"})
	res := e.want(200, 0, "POST", path, token, M{"username": "Novata", "name": "Nome", "bio": "oi", "pronouns": "ela/dela", "is_private": true})
	if str(field(res.JSON, "profile.username")) != "Novata" || field(res.JSON, "profile.is_private") != true {
		t.Error(string(res.Raw))
	}
	e.want(400, 1001, "POST", path, token, M{"username": "outra"})
	if got := e.want(200, 0, "GET", path, token, nil); got.Str("username") != "Novata" || got.Str("bio") != "oi" {
		t.Error(string(got.Raw))
	}
}

func TestModifyProfile(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	testenv.NewAccount(t, e.db, "bia")
	const path = "/user/profile"
	e.want(400, 5, "PATCH", path, a.Token, "x")
	e.want(401, 1, "PATCH", path, "", M{"bio": "x"})
	for name, body := range map[string]M{
		"vazio": {}, "username (tem rota própria)": {"username": "outro"},
		"nome longo": {"name": strings.Repeat("a", 51)}, "bio longa": {"bio": strings.Repeat("a", 161)}, "pronomes": {"pronouns": strings.Repeat("a", 31)},
	} {
		e.check(e.do("PATCH", path, a.Token, body), 400, 5, name)
	}
	res := e.want(200, 0, "PATCH", path, a.Token, M{"name": "  Ana    Maria ", "bio": " linha ", "pronouns": "ela"})
	if res.Str("name") != "Ana Maria" || res.Str("bio") != "linha" || res.Str("pronoun") != "ela" {
		t.Error(string(res.Raw))
	}
	res = e.want(200, 0, "PATCH", path, a.Token, M{"name": nil})
	if _, has := res.Obj()["name"]; has {
		t.Error("name null remove o nome:", string(res.Raw))
	}
	e.want(200, 0, "PATCH", path, a.Token, M{"name": "  "})

	for _, bad := range []M{{"twitter": "a/b"}, {"youtube": "a?b=1"}, {"reddit": "u/ana"}, {"instagram": ".."}, {"discord": "a"}, {"discord": "a b"}, {"github": "-ana"}, {"github": "a--b"}} {
		e.check(e.do("PATCH", path, a.Token, bad), 400, 5, "rede inválida")
	}
	res = e.want(200, 0, "PATCH", path, a.Token, M{"twitter": "ana", "discord": "123456789012345678"})
	if res.Str("twitter") != "ana" || res.Str("discord") != "123456789012345678" {
		t.Error(string(res.Raw))
	}
	res = e.want(200, 0, "PATCH", path, a.Token, M{"discord": "Ana.Maria", "github": "ana-maria"})
	if res.Str("discord") != "ana.maria" || res.Str("github") != "ana-maria" {
		t.Error(string(res.Raw))
	}
	res = e.want(200, 0, "PATCH", path, a.Token, M{"twitter": ""})
	if _, has := res.Obj()["twitter"]; has {
		t.Error("vazio remove a rede:", string(res.Raw))
	}
}

func TestProfileSettingsAndPrivacy(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	for _, path := range []string{"/user/profile/settings", "/user/profile/privacy"} {
		e.want(400, 5, "PATCH", path, a.Token, "[")
		e.want(401, 1, "PATCH", path, "", M{})
		e.want(200, 0, "PATCH", path, a.Token, nil)
	}
	e.want(400, 5, "PATCH", "/user/profile/settings", a.Token, M{"acknowledgments_from": "EVERYONE"})
	e.want(400, 5, "PATCH", "/user/profile/settings", a.Token, M{"acknowledgment_comments_from": "x"})
	res := e.want(200, 0, "PATCH", "/user/profile/settings", a.Token, M{"acknowledgments_from": "NOBODY", "acknowledgment_comments_from": "BEST_FRIENDS"})
	if res.Str("acknowledgments_from") != "NOBODY" || res.Str("acknowledgment_comments_from") != "BEST_FRIENDS" {
		t.Error(res.Obj())
	}
	e.want(400, 5, "PATCH", "/user/profile/privacy", a.Token, M{"comments_from": "x"})
	res = e.want(200, 0, "PATCH", "/user/profile/privacy", a.Token, M{"is_private": true, "comments_from": "NOBODY", "hide_follow_relations": true})
	if res.Obj()["is_private"] != true || res.Str("comments_from") != "NOBODY" || res.Obj()["hide_follow_relations"] != true {
		t.Error(res.Obj())
	}
	// Ao abrir o perfil, os pedidos pendentes são aceitos.
	e.want(200, 0, "POST", "/profiles/ana/follow", b.Token, nil)
	e.want(200, 0, "PATCH", "/user/profile/privacy", a.Token, M{"is_private": false})
	if e.count(&tables.ProfileFollow{}, "status = 'accepted'") != 1 {
		t.Error("pedido pendente")
	}
}

func TestOwnAcknowledgments(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	ack := tables.Acknowledgment{SenderID: b.Profile.ID, ReceiverID: a.Profile.ID, Message: "valeu"}
	e.ok(e.db.Omit("Sender", "Receiver").Create(&ack).Error)
	const path = "/user/profile/acknowledgments"
	id := path + "/" + str(ack.ID)
	e.want(401, 1, "GET", path, "", nil)
	e.want(401, 1, "PATCH", id+"/approve", "", nil)
	e.want(401, 1, "DELETE", id, "", nil)
	e.want(400, 5, "GET", path+"?status=x", a.Token, nil)
	e.want(400, 5, "GET", path+"?organization_id=x", a.Token, nil)
	for query, n := range map[string]int{"": 1, "?status=pending": 1, "?status=approved": 0} {
		if got := e.want(200, 0, "GET", path+query, a.Token, nil); len(got.List()) != n {
			t.Errorf("%q: %s", query, got.Raw)
		}
	}
	e.want(404, 1001, "PATCH", id+"/approve", b.Token, nil) // só quem recebeu
	e.want(404, 1001, "PATCH", path+"/x/approve", a.Token, nil)
	res := e.want(200, 0, "PATCH", id+"/approve", a.Token, nil)
	if res.Obj()["is_approved"] != true || str(field(res.JSON, "sender.username")) != "bia" {
		t.Error(string(res.Raw))
	}
	if got := e.want(200, 0, "GET", path+"?status=approved", a.Token, nil); len(got.List()) != 1 {
		t.Error(string(got.Raw))
	}
	e.want(401, 1, "PATCH", id+"/unapprove", "", nil)
	e.want(404, 1001, "PATCH", id+"/unapprove", b.Token, nil)
	if got := e.want(200, 0, "PATCH", id+"/unapprove", a.Token, nil); got.Obj()["is_approved"] != false {
		t.Error(string(got.Raw))
	}
	if got := e.want(200, 0, "GET", path+"?status=pending", a.Token, nil); len(got.List()) != 1 {
		t.Error(string(got.Raw))
	}
	e.want(404, 1001, "DELETE", id, b.Token, nil)
	e.want(404, 1001, "DELETE", path+"/0", a.Token, nil)
	e.want(204, 0, "DELETE", id, a.Token, nil)
	if e.count(&tables.Acknowledgment{}, "true") != 0 {
		t.Error("não apagou")
	}
}

func TestOwnXPBlocksAndHistory(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	p := testenv.NewPost(t, e.db, b, "um")
	q := testenv.NewPost(t, e.db, b, "dois")

	for _, path := range []string{"/user/profile/xp", "/user/profile/blocks", "/user/profile/history"} {
		e.want(401, 1, "GET", path, "", nil)
	}
	e.want(400, 5, "GET", "/user/profile/xp?organization_id=0", a.Token, nil)
	e.want(400, 5, "GET", "/user/profile/blocks?organization_id=x", a.Token, nil)
	if got := e.want(200, 0, "GET", "/user/profile/xp", b.Token, nil); str(got.Obj()["xp"]) != "40" { // 20 das postagens e 20 da conquista
		t.Error(string(got.Raw))
	}
	testenv.Block(t, e.db, a, b)
	if got := e.want(200, 0, "GET", "/user/profile/blocks", a.Token, nil); str(field(got.JSON, "0.profile.username")) != "bia" {
		t.Error(string(got.Raw))
	}
	e.db.Delete(&tables.ProfileBlock{}, "true")

	e.want(204, 0, "POST", "/posts/"+str(p.ID)+"/seen", a.Token, nil)
	time.Sleep(5 * time.Millisecond)
	e.want(204, 0, "POST", "/posts/seen", a.Token, M{"post_ids": []any{str(q.ID), q.ID, 999}})
	history := e.want(200, 0, "GET", "/user/profile/history", a.Token, nil)
	if len(history.List()) != 2 || str(field(history.JSON, "0.post.id")) != str(q.ID) {
		t.Fatal(string(history.Raw))
	}
	e.want(401, 1, "DELETE", "/user/profile/history", "", nil)
	e.want(401, 1, "DELETE", "/user/profile/history/1", "", nil)
	e.want(404, 11, "DELETE", "/user/profile/history/x", a.Token, nil)
	e.want(204, 0, "DELETE", "/user/profile/history/"+str(q.ID), a.Token, nil)
	if got := e.want(200, 0, "GET", "/user/profile/history", a.Token, nil); len(got.List()) != 1 {
		t.Error(string(got.Raw))
	}
	e.want(204, 0, "DELETE", "/user/profile/history", a.Token, nil)
	if e.count(&tables.ProfilePostHistory{}, "true") != 0 {
		t.Error("histórico")
	}
}

func TestGithubIntegration(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	const path = "/user/profile/github-integration"
	e.want(401, 1, "GET", path, "", nil)
	e.want(400, 5, "GET", path+"?organization_id=x", a.Token, nil)
	e.want(400, 5, "POST", path, a.Token, M{"repository": "semBarra"})
	e.want(401, 1, "POST", path, "", M{"repository": "a/b"})
	res := e.want(201, 0, "POST", path, a.Token, M{"repository": "Ana/Repo"})
	id, secret := str(res.Obj()["id"]), res.Str("secret")
	hook := strings.TrimPrefix(res.Str("webhook_url"), "/api/v1")
	if len(secret) != 40 || hook != path+"/"+id {
		t.Fatal(res.Obj())
	}
	list := e.want(200, 0, "GET", path, a.Token, nil)
	if len(list.List()) != 1 || strings.Contains(string(list.Raw), secret) {
		t.Error(string(list.Raw))
	}

	send := func(url, event, payload, key string) response {
		mac := hmac.New(sha256.New, []byte(key))
		mac.Write([]byte(payload))
		return e.send("POST", url, "", payload, opts{headers: map[string]string{"X-GitHub-Event": event, "X-Hub-Signature-256": "sha256=" + hex.EncodeToString(mac.Sum(nil))}})
	}
	push := `{"ref":"refs/heads/main","repository":{"full_name":"ana/repo"},"pusher":{"name":"ana"},"commits":[{"id":"0123456789","message":"arruma\ndetalhe"}]}`
	e.check(send(path+"/1", "push", push, secret), 404, 1001, "integração inexistente")
	e.check(send(path+"/x", "push", push, secret), 404, 1001, "id inválido")
	e.check(send(hook, "push", push, "outra"), 401, 1002, "assinatura errada")
	e.check(e.do("POST", hook, "", push), 401, 1002, "sem assinatura")
	e.check(send(hook, "ping", `{}`, secret), 200, 0, "ping")
	e.check(send(hook, "push", "{", secret), 400, 5, "JSON inválido")
	e.check(send(hook, "push", `{"repository":{"full_name":"x/y"}}`, secret), 400, 1003, "outro repositório")
	e.check(send(hook, "star", push, secret), 204, 0, "evento ignorado")
	got := send(hook, "push", push, secret)
	e.check(got, 201, 0, "push")
	var post tables.Post
	e.ok(e.db.Preload("Fragments").First(&post, "id = ?", str(got.Obj()["post_id"])).Error)
	if post.Type != db_enums.PostTypeGithub || post.Title != "Push em ana/repo" || !strings.Contains(post.Fragments[0].Content, "- 0123456 arruma") || strings.Contains(post.Fragments[0].Content, "detalhe") {
		t.Errorf("%+v", post)
	}
	// A mesma entrega reenviada não publica de novo.
	e.check(send(hook, "push", push, secret), 204, 0, "push repetido")

	e.want(401, 1, "DELETE", path+"/"+id, "", nil)
	e.want(404, 1001, "DELETE", path+"/"+id, b.Token, nil)
	e.want(404, 1001, "DELETE", path+"/x", a.Token, nil)
	e.want(204, 0, "DELETE", path+"/"+id, a.Token, nil)

	for i := range 20 {
		e.want(201, 0, "POST", path, a.Token, M{"repository": fmt.Sprintf("a/r%d", i)})
	}
	e.want(400, 1004, "POST", path, a.Token, M{"repository": "a/demais"})
}
