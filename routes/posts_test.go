package routes_test

import (
	"strings"
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func text(content string) M { return M{"type": "TEXT", "content": content} }

func data(fragments ...M) M { return M{"data": fragments} }

// with copia body acrescentando chaves.
func with(body M, kv ...any) M {
	out := M{}
	for k, v := range body {
		out[k] = v
	}
	for i := 0; i < len(kv); i += 2 {
		out[kv[i].(string)] = kv[i+1]
	}
	return out
}

func TestCreatePost(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	org := testenv.NewOrg(t, e.db, a, "empresa")
	org.Add(t, e.db, b, "accepted")
	c := testenv.NewCommunity(t, e.db, a, "com", "")
	general := testenv.Channel(t, e.db, c.ID, "geral")
	news := testenv.Channel(t, e.db, c.ID, "anúncios")
	category := testenv.Channel(t, e.db, c.ID, "Conversas")

	ok := data(text("olá"))
	e.want(400, 5, "POST", "/posts", a.Token, "x")
	e.want(400, 1001, "POST", "/posts", a.Token, M{"data": []M{}})
	e.want(400, 1002, "POST", "/posts", a.Token, data(text(strings.Repeat("é", 2501)), text(strings.Repeat("é", 2500))))
	e.want(400, 1005, "POST", "/posts", a.Token, data(M{"type": "IMAGE", "pid": []string{"x"}}))
	e.want(401, 1, "POST", "/posts", "", ok)
	res := e.want(201, 0, "POST", "/posts", a.Token, with(ok, "title", "Título", "type", "GITHUB"))
	if str(field(res.JSON, "post.title")) != "Título" || str(field(res.JSON, "post.type")) != "POST" || str(field(res.JSON, "post.author.username")) != "ana" {
		t.Error(string(res.Raw))
	}
	id := str(field(res.JSON, "post.id"))
	res = e.want(201, 0, "POST", "/posts", a.Token, data(M{"type": "POLL", "title": "Qual?", "options": []string{"a", "b"}, "ends_at": 60}))
	if field(res.JSON, "post.fragments.0.ends_at") == nil || str(field(res.JSON, "post.fragments.0.options.1.option")) != "b" {
		t.Error(string(res.Raw))
	}

	// Comentários.
	e.want(201, 0, "POST", "/posts", b.Token, with(ok, "parent_id", mustUint(e, id)))
	e.want(400, 11, "POST", "/posts", b.Token, with(ok, "parent_id", 999))
	e.db.Model(&a.Profile).Update("comments_from", db_enums.ProfileAudienceFriends)
	e.want(403, 1003, "POST", "/posts", b.Token, with(ok, "parent_id", mustUint(e, id)))

	// Organização.
	e.want(400, 8, "POST", "/posts", a.Token, with(ok, "organization_id", 1))
	e.want(403, 13, "POST", "/posts", b.Token, with(ok, "organization_id", org.Organization.ID))
	res = e.want(201, 0, "POST", "/posts", a.Token, with(ok, "organization_id", org.Organization.ID))
	if str(field(res.JSON, "post.author.username")) != "empresa" {
		t.Error(string(res.Raw))
	}

	// Comunidade.
	in := func(channel uint64) M { return with(ok, "community", "COM", "channel_id", channel) }
	e.want(400, 9, "POST", "/posts", a.Token, with(ok, "community", "nada"))
	e.want(400, 9, "POST", "/posts", a.Token, with(ok, "channel_id", general.ID))
	e.want(400, 1004, "POST", "/posts", a.Token, with(ok, "community", "com"))
	e.want(400, 1001, "POST", "/posts", a.Token, in(category.ID))
	e.want(403, 14, "POST", "/posts", a.Token, in(999))
	e.want(403, 14, "POST", "/posts", b.Token, in(news.ID))
	res = e.want(201, 0, "POST", "/posts", b.Token, in(general.ID))
	inCommunity := mustUint(e, str(field(res.JSON, "post.id")))
	// O comentário herda comunidade e canal do pai.
	e.want(201, 0, "POST", "/posts", a.Token, with(ok, "parent_id", inCommunity))
	e.want(400, 1004, "POST", "/posts", a.Token, with(ok, "parent_id", inCommunity, "community", "com", "channel_id", news.ID))
	other := testenv.NewCommunity(t, e.db, a, "outra", "")
	e.want(400, 12, "POST", "/posts", a.Token, with(ok, "parent_id", inCommunity, "community", other.Name))
	testenv.Join(t, e.db, c.ID, b)
	e.db.Model(&tables.CommunityMember{}).Where("community_id = ? AND profile_id = ?", c.ID, b.Profile.ID).Update("muted_until", time.Now().Add(time.Hour))
	e.want(403, 14, "POST", "/posts", b.Token, in(general.ID))
}

func TestInvalidFragmentsAreRejected(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	accepted := []string{}
	for name, fragment := range map[string]M{
		"texto vazio": text("  "), "enquete sem opções": {"type": "POLL", "title": "x", "ends_at": 10},
		"enquete sem prazo": {"type": "POLL", "title": "x", "options": []string{"a", "b"}}, "EVENT sem rota de eventos": {"type": "EVENT"},
	} {
		if res := e.do("POST", "/posts", a.Token, data(fragment)); res.Status != 400 {
			accepted = append(accepted, name)
		}
	}
	if len(accepted) > 0 {
		testenv.Bug(t, "POST /posts não chama PostFragment.Validate e aceita fragmentos inválidos: "+strings.Join(accepted, ", "))
	}
}

func TestGetDeletePatchPost(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	p := testenv.NewPost(t, e.db, a, "original")
	url := "/posts/" + str(p.ID)

	e.want(200, 0, "GET", url, "", nil) // postagem pública
	e.want(404, 11, "GET", "/posts/x", a.Token, nil)
	e.want(404, 11, "GET", "/posts/999", a.Token, nil)
	got := e.want(200, 0, "GET", url, b.Token, nil)
	if str(field(got.JSON, "fragments.0.content")) != "original" || str(field(got.JSON, "author.username")) != "ana" {
		t.Error(string(got.Raw))
	}

	patch := M{"title": " novo ", "data": []M{text("editado")}}
	e.want(404, 11, "PATCH", "/posts/x", a.Token, patch)
	e.want(400, 5, "PATCH", url, a.Token, "[")
	e.want(400, 5, "PATCH", url, a.Token, M{})
	e.want(400, 1001, "PATCH", url, a.Token, M{"title": strings.Repeat("a", 301)})
	e.want(400, 1001, "PATCH", url, a.Token, M{"data": []M{}})
	e.want(400, 1005, "PATCH", url, a.Token, data(M{"type": "IMAGE", "pid": []string{"x"}}))
	e.want(400, 1002, "PATCH", url, a.Token, data(text(strings.Repeat("a", 5001))))
	e.want(401, 1, "PATCH", url, "", patch)
	e.want(404, 11, "PATCH", "/posts/999", a.Token, patch)
	e.want(403, 12, "PATCH", url, b.Token, patch)
	res := e.want(200, 0, "PATCH", url, a.Token, patch)
	if str(field(res.JSON, "post.title")) != "novo" || str(field(res.JSON, "post.fragments.0.content")) != "editado" {
		t.Error(string(res.Raw))
	}
	poll := testenv.NewPost(t, e.db, a, "", testenv.WithPoll(time.Hour))
	e.want(400, 1004, "PATCH", "/posts/"+str(poll.ID), a.Token, data(text("x")))
	e.want(200, 0, "PATCH", "/posts/"+str(poll.ID), a.Token, M{"title": "ok"})
	event := testenv.NewPost(t, e.db, a, "", testenv.WithEvent(time.Hour))
	e.want(400, 1003, "PATCH", "/posts/"+str(event.ID), a.Token, M{"title": "x"})

	e.want(401, 1, "DELETE", url, "", nil)
	e.want(404, 11, "DELETE", "/posts/x", a.Token, nil)
	e.want(404, 1001, "DELETE", "/posts/999", a.Token, nil)
	e.want(403, 12, "DELETE", url, b.Token, nil)
	e.want(200, 0, "DELETE", url, a.Token, nil)
	e.want(404, 11, "GET", url, a.Token, nil)
	if e.count(&tables.Post{}, "id = ? AND deleted AND deleted_at IS NOT NULL", p.ID) != 1 {
		t.Error("exclusão lógica")
	}
}

func TestOrganizationPostEdit(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	org := testenv.NewOrg(t, e.db, a, "empresa")
	org.Add(t, e.db, b, "accepted")
	res := e.want(201, 0, "POST", "/posts", a.Token, with(data(text("x")), "organization_id", org.Organization.ID))
	url := "/posts/" + str(field(res.JSON, "post.id"))
	body := M{"title": "y", "organization_id": org.Organization.ID}
	e.want(403, 13, "PATCH", url, b.Token, body)
	e.want(200, 0, "PATCH", url, a.Token, body)
}

func TestRepostAndQuote(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	p := testenv.NewPost(t, e.db, a, "original")
	url := "/posts/" + str(p.ID)

	e.want(404, 11, "POST", "/posts/x/repost", b.Token, nil)
	e.want(400, 5, "POST", url+"/repost", b.Token, "[")
	e.want(401, 1, "POST", url+"/repost", "", nil)
	e.want(404, 11, "POST", "/posts/999/repost", b.Token, nil)
	res := e.want(201, 0, "POST", url+"/repost", b.Token, nil)
	if str(field(res.JSON, "post.type")) != "REPOST" || str(field(res.JSON, "post.parent_id")) != str(p.ID) {
		t.Error(string(res.Raw))
	}

	q := data(text("comentando"))
	e.want(404, 11, "POST", "/posts/x/quote", b.Token, q)
	e.want(400, 1001, "POST", url+"/quote", b.Token, M{})
	e.want(400, 1005, "POST", url+"/quote", b.Token, data(M{"type": "IMAGE", "pid": []string{"x"}}))
	e.want(400, 1002, "POST", url+"/quote", b.Token, data(text(strings.Repeat("a", 5001))))
	e.want(401, 1, "POST", url+"/quote", "", q)
	e.want(404, 11, "POST", "/posts/999/quote", b.Token, q)
	res = e.want(201, 0, "POST", url+"/quote", b.Token, q)
	if str(field(res.JSON, "post.type")) != "QUOTE" {
		t.Error(string(res.Raw))
	}

	// Comunidade: quem está mutado não reposta.
	c := testenv.NewCommunity(t, e.db, a, "com", "")
	inC := testenv.NewPost(t, e.db, a, "x", testenv.InChannel(testenv.Channel(t, e.db, c.ID, "geral")))
	testenv.Join(t, e.db, c.ID, b)
	e.db.Model(&tables.CommunityMember{}).Where("profile_id = ?", b.Profile.ID).Update("muted_until", time.Now().Add(time.Hour))
	e.want(403, 14, "POST", "/posts/"+str(inC.ID)+"/repost", b.Token, nil)
	e.want(403, 14, "POST", "/posts/"+str(inC.ID)+"/quote", b.Token, q)
}

func TestRepostAndQuoteInCommunity(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	p := testenv.NewPost(t, e.db, a, "original")
	url := "/posts/" + str(p.ID)
	c := testenv.NewCommunity(t, e.db, a, "com", "")
	channel := testenv.Channel(t, e.db, c.ID, "geral")
	testenv.Join(t, e.db, c.ID, b)

	to := M{"community": "com", "channel_id": channel.ID}
	quote := with(with(data(text("veja")), "community", "com"), "channel_id", channel.ID)
	for kind, body := range map[string]M{"repost": to, "quote": quote} {
		res := e.want(201, 0, "POST", url+"/"+kind, b.Token, body)
		if e.count(&tables.Post{}, "id = ? AND community_id = ? AND community_channel_id = ?", str(field(res.JSON, "post.id")), c.ID, channel.ID) != 1 {
			t.Error("fora do canal:", string(res.Raw))
		}
	}
	e.want(400, 1004, "POST", url+"/repost", b.Token, M{"community": "com"})
	e.want(400, 9, "POST", url+"/repost", b.Token, M{"channel_id": channel.ID})
	e.want(400, 9, "POST", url+"/repost", b.Token, M{"community": "nada", "channel_id": channel.ID})

	// Postagem de comunidade privada não sai dela.
	secret := testenv.NewCommunity(t, e.db, a, "secreta", "PRIVATE")
	inSecret := testenv.NewPost(t, e.db, a, "x", testenv.InChannel(testenv.Channel(t, e.db, secret.ID, "geral")))
	e.want(403, 14, "POST", "/posts/"+str(inSecret.ID)+"/repost", a.Token, to)

	e.db.Model(&tables.CommunityMember{}).Where("profile_id = ?", b.Profile.ID).Update("muted_until", time.Now().Add(time.Hour))
	e.want(403, 14, "POST", url+"/repost", b.Token, to)
}

func TestPostScore(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	c := testenv.NewAccount(t, e.db, "caio")
	p := testenv.NewPost(t, e.db, a, "original")
	url := "/posts/" + str(p.ID)
	score := func(want string) {
		t.Helper()
		if got := str(field(e.want(200, 0, "GET", url, a.Token, nil).JSON, "score")); got != want {
			t.Error("score:", got, "esperado:", want)
		}
	}
	score("0")
	e.want(201, 0, "POST", url+"/like", a.Token, M{"type": "UPVOTE"})
	score("1")
	e.want(201, 0, "POST", url+"/like", b.Token, M{"type": "DOWNVOTE"})
	e.want(201, 0, "POST", url+"/like", c.Token, M{"type": "DOWNVOTE"})
	score("-1")
	// my_vote é de quem está vendo; sem voto, o campo não vem.
	vote := func(token string, want any) {
		t.Helper()
		if got := field(e.want(200, 0, "GET", url, token, nil).JSON, "my_vote"); got != want {
			t.Error("my_vote:", got, "esperado:", want)
		}
	}
	vote(a.Token, "UPVOTE")
	vote(b.Token, "DOWNVOTE")
	e.want(201, 0, "DELETE", url+"/like", a.Token, M{})
	vote(a.Token, nil)
	// Também vem nas listas.
	res := e.want(201, 0, "POST", "/posts", b.Token, with(data(text("comentário")), "parent_id", p.ID))
	// Comentário nasce com o upvote do autor.
	if str(field(res.JSON, "post.score")) != "1" || field(res.JSON, "post.my_vote") != "UPVOTE" {
		t.Error("criado sem o voto do autor:", string(res.Raw))
	}
	e.want(201, 0, "POST", "/posts/"+str(field(res.JSON, "post.id"))+"/like", a.Token, M{"type": "DOWNVOTE"})
	list := e.want(200, 0, "GET", url+"/comments", a.Token, nil)
	if !strings.Contains(string(list.Raw), `"score":0`) || !strings.Contains(string(list.Raw), `"my_vote":"DOWNVOTE"`) {
		t.Error("lista sem score:", string(list.Raw))
	}
}

func TestRepostAsOrganization(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	org := testenv.NewOrg(t, e.db, a, "empresa")
	p := testenv.NewPost(t, e.db, a, "original")
	res := e.do("POST", "/posts/"+str(p.ID)+"/repost", a.Token, M{"organization_id": org.Organization.ID})
	if res.Status != 201 {
		testenv.Bug(t, "repost.go passa usuário nil a CreatePost: repostar como organização falha com "+str(res.Status))
	}
}

func TestLikes(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	org := testenv.NewOrg(t, e.db, a, "empresa")
	org.Add(t, e.db, b, "accepted")
	p := testenv.NewPost(t, e.db, a, "x")
	url := "/posts/" + str(p.ID) + "/like"
	up, down := M{"type": "UPVOTE"}, M{"type": "DOWNVOTE"}

	for _, c := range []struct {
		method string
		body   M
	}{{"POST", up}, {"PATCH", up}, {"DELETE", M{}}} {
		e.want(400, 5, c.method, url, a.Token, "[")
		e.want(404, 11, c.method, "/posts/x/like", a.Token, c.body)
		e.want(401, 1, c.method, url, "", c.body)
		e.want(404, 11, c.method, "/posts/999/like", a.Token, c.body)
		e.want(403, 13, c.method, url, b.Token, with(c.body, "organization_id", org.Organization.ID))
		stranger := testenv.NewAccount(t, e.db, "")
		e.want(403, 12, c.method, url, stranger.Token, with(c.body, "organization_id", org.Organization.ID))
	}
	e.want(400, 1001, "PATCH", url, b.Token, down)
	e.want(400, 1001, "DELETE", url, b.Token, M{})
	e.want(201, 0, "POST", url, b.Token, up)
	e.want(400, 1001, "POST", url, b.Token, down)
	e.want(400, 1002, "PATCH", url, b.Token, up)
	e.want(201, 0, "PATCH", url, b.Token, down)
	e.want(201, 0, "DELETE", url, b.Token, M{})
	e.want(201, 0, "POST", url, a.Token, with(up, "organization_id", org.Organization.ID))
	if e.count(&tables.PostLike{}, "profile_id = ?", org.Profile.ID) != 1 {
		t.Error("voto da organização")
	}

	c := testenv.NewCommunity(t, e.db, a, "com", "")
	inC := testenv.NewPost(t, e.db, a, "x", testenv.InChannel(testenv.Channel(t, e.db, c.ID, "geral")))
	testenv.Join(t, e.db, c.ID, b)
	e.db.Model(&tables.CommunityMember{}).Where("profile_id = ?", b.Profile.ID).Update("muted_until", time.Now().Add(time.Hour))
	e.want(403, 14, "POST", "/posts/"+str(inC.ID)+"/like", b.Token, up)
	e.want(403, 14, "PATCH", "/posts/"+str(inC.ID)+"/like", b.Token, up)
}

func TestPolls(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	org := testenv.NewOrg(t, e.db, a, "empresa")
	p := testenv.NewPost(t, e.db, a, "", testenv.WithPoll(time.Hour))
	frag := p.Fragments[0]
	option := frag.Options[0].ID
	base := "/posts/" + str(p.ID) + "/polls/" + str(frag.ID)
	body := M{"option_id": option}

	e.want(400, 5, "POST", base+"/vote", b.Token, M{})
	e.want(404, 11, "POST", "/posts/x/polls/1/vote", b.Token, body)
	e.want(404, 11, "POST", "/posts/1/polls/x/vote", b.Token, body)
	e.want(401, 1, "POST", base+"/vote", "", body)
	e.want(403, 8, "POST", base+"/vote", b.Token, M{"option_id": option, "organization_id": org.Organization.ID})
	e.want(404, 11, "POST", "/posts/999/polls/1/vote", b.Token, body)
	e.want(404, 1001, "POST", "/posts/"+str(p.ID)+"/polls/999/vote", b.Token, body)
	e.want(404, 1002, "POST", base+"/vote", b.Token, M{"option_id": 999})

	e.want(401, 1, "GET", base+"/votes", "", nil)
	e.want(404, 11, "GET", "/posts/x/polls/1/votes", b.Token, nil)
	e.want(404, 1001, "GET", "/posts/"+str(p.ID)+"/polls/x/votes", b.Token, nil)
	e.want(400, 5, "GET", base+"/votes?organization_id=x", b.Token, nil)
	e.want(404, 11, "GET", "/posts/999/polls/1/votes", b.Token, nil)
	e.want(404, 1001, "GET", "/posts/"+str(p.ID)+"/polls/999/votes", b.Token, nil)
	e.want(403, 1002, "GET", base+"/votes", b.Token, nil)
	// Antes de votar, a postagem não expõe a contagem.
	if got := e.want(200, 0, "GET", "/posts/"+str(p.ID), b.Token, nil); field(got.JSON, "fragments.0.options.0.votes") != nil {
		t.Error("contagem exposta:", string(got.Raw))
	}
	if got := e.want(200, 0, "GET", "/posts/"+str(p.ID), "", nil); field(got.JSON, "fragments.0.options.0.votes") != nil {
		t.Error("contagem exposta a visitante:", string(got.Raw))
	}

	e.want(200, 0, "POST", base+"/vote", b.Token, body)
	e.want(403, 1003, "POST", base+"/vote", b.Token, body)
	e.want(200, 0, "POST", base+"/vote", a.Token, M{"option_id": option, "organization_id": org.Organization.ID})
	res := e.want(200, 0, "GET", base+"/votes", b.Token, nil)
	if str(res.Obj()["total"]) != "2" || str(res.Obj()["my_vote"]) != str(option) || res.Obj()["ended"] != false {
		t.Error(string(res.Raw))
	}
	e.want(200, 0, "GET", base+"/votes", a.Token, nil) // autora vê sem votar

	ended := testenv.NewPost(t, e.db, a, "", testenv.WithPoll(-time.Minute))
	url := "/posts/" + str(ended.ID) + "/polls/" + str(ended.Fragments[0].ID)
	e.want(403, 1004, "POST", url+"/vote", b.Token, M{"option_id": ended.Fragments[0].Options[0].ID})
	e.want(200, 0, "GET", url+"/votes", b.Token, nil)

	c := testenv.NewCommunity(t, e.db, a, "com", "")
	inC := testenv.NewPost(t, e.db, a, "", testenv.WithPoll(time.Hour), testenv.InChannel(testenv.Channel(t, e.db, c.ID, "geral")))
	testenv.Join(t, e.db, c.ID, b)
	e.db.Model(&tables.CommunityMember{}).Where("profile_id = ?", b.Profile.ID).Update("muted_until", time.Now().Add(time.Hour))
	e.want(403, 14, "POST", "/posts/"+str(inC.ID)+"/polls/"+str(inC.Fragments[0].ID)+"/vote", b.Token, body)
}

func TestCommentsSeenAndReports(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	p := testenv.NewPost(t, e.db, a, "x")
	testenv.NewPost(t, e.db, b, "resposta", testenv.ReplyTo(p))
	url := "/posts/" + str(p.ID)

	e.want(200, 0, "GET", url+"/comments", "", nil) // postagem pública
	e.want(404, 11, "GET", "/posts/x/comments", a.Token, nil)
	e.want(400, 5, "GET", url+"/comments?organization_id=x", a.Token, nil)
	e.want(404, 11, "GET", "/posts/999/comments", a.Token, nil)
	got := e.want(200, 0, "GET", url+"/comments?page=-1&limit=1000", a.Token, nil)
	if len(got.List()) != 1 || str(field(got.JSON, "0.fragments.0.content")) != "resposta" {
		t.Error(string(got.Raw))
	}
	testenv.Block(t, e.db, a, b)
	if got := e.want(200, 0, "GET", url+"/comments", a.Token, nil); len(got.List()) != 0 {
		t.Error("comentário de bloqueado:", string(got.Raw))
	}
	e.db.Delete(&tables.ProfileBlock{}, "true")

	e.want(404, 11, "POST", "/posts/x/seen", a.Token, nil)
	e.want(401, 1, "POST", url+"/seen", "", nil)
	e.want(404, 11, "POST", "/posts/999/seen", a.Token, nil)
	for _, body := range []any{"", M{}, M{"post_ids": []any{}}, M{"post_ids": []any{"x"}}, M{"post_ids": []any{0}}, M{"post_ids": []any{true}}, M{"post_ids": make([]int, 101)}} {
		e.want(400, 5, "POST", "/posts/seen", a.Token, body)
	}
	e.want(401, 1, "POST", "/posts/seen", "", M{"post_ids": []any{1}})

	report := M{"reason": "HATE"}
	e.want(404, 11, "POST", "/posts/x/report", b.Token, report)
	e.want(400, 5, "POST", url+"/report", b.Token, M{})
	e.want(401, 1, "POST", url+"/report", "", report)
	e.want(404, 11, "POST", "/posts/999/report", b.Token, report)
	e.want(400, 5, "POST", url+"/report", a.Token, report)
	e.want(204, 0, "POST", url+"/report", b.Token, report)
	e.want(409, 1002, "POST", url+"/report", b.Token, report)
}

func TestFeeds(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	e.want(200, 0, "GET", "/feed", "", nil) // feed público
	testenv.Follow(t, e.db, a, b)
	testenv.NewPost(t, e.db, b, "novidade")
	got := e.want(200, 0, "GET", "/feed", a.Token, nil)
	if len(got.List()) != 1 || str(field(got.JSON, "0.fragments.0.content")) != "novidade" {
		t.Error(string(got.Raw))
	}
}

// Postagem de comunidade privada não pode ser lida por quem não é membro.
func TestPrivateCommunityPostIsHidden(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	c := testenv.NewCommunity(t, e.db, a, "secreta", db_enums.CommunityVisibilityTypePrivate)
	p := testenv.NewPost(t, e.db, a, "segredo", testenv.InChannel(testenv.Channel(t, e.db, c.ID, "geral")))
	if res := e.do("GET", "/posts/"+str(p.ID), b.Token, nil); res.Status == 200 {
		testenv.Bug(t, "SEGURANÇA: ProfileCanSeePost libera qualquer postagem de comunidade; quem não é membro lê postagem de comunidade privada por GET /posts/:id")
	}
}

func TestLikeWithUnknownOrganization(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	p := testenv.NewPost(t, e.db, a, "x")
	url := "/posts/" + str(p.ID) + "/like"
	broken := []string{}
	for method, body := range map[string]M{"POST": {"type": "UPVOTE"}, "PATCH": {"type": "UPVOTE"}, "DELETE": {}} {
		if res := e.do(method, url, a.Token, with(body, "organization_id", 1)); res.Status >= 500 {
			broken = append(broken, method)
		}
	}
	if len(broken) > 0 {
		testenv.Bug(t, "curtida com organization_id inexistente responde 500 em vez de 404 ("+strings.Join(broken, ", ")+")")
	}
}

// ShareExternal só vale para postagens de outra comunidade e não substitui a permissão de postar.
func TestRepostAndQuoteExternalPermission(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	origem := testenv.NewCommunity(t, e.db, a, "origem", "")
	alvo := testenv.NewCommunity(t, e.db, a, "alvo", "")
	testenv.Join(t, e.db, alvo.ID, b)
	foreign := testenv.NewPost(t, e.db, a, "de fora", testenv.InChannel(testenv.Channel(t, e.db, origem.ID, "geral")))
	local := testenv.NewPost(t, e.db, a, "daqui", testenv.InChannel(testenv.Channel(t, e.db, alvo.ID, "geral")))
	channel := testenv.Channel(t, e.db, alvo.ID, "geral")

	// Ajusta o que a Bia pode neste canal (sobrescrita do membro vence a dos cargos).
	set := func(allowed, denied db_enums.CommunityPerm) {
		e.ok(e.db.Where("profile_id = ?", b.Profile.ID).Delete(&tables.CommunityChannelMemberPerm{}).Error)
		e.ok(e.db.Omit("CommunityChannel", "CommunityMember").Create(&tables.CommunityChannelMemberPerm{
			CommunityChannelID: channel.ID, CommunityID: alvo.ID, ProfileID: b.Profile.ID, AllowedPerms: allowed, DeniedPerms: denied,
		}).Error)
	}
	to := M{"community": "alvo", "channel_id": channel.ID}
	quote := with(with(data(text("veja")), "community", "alvo"), "channel_id", channel.ID)
	try := func(p *tables.Post, status int) {
		t.Helper()
		e.want(status, map[bool]int{true: 0, false: 14}[status == 201], "POST", "/posts/"+str(p.ID)+"/repost", b.Token, to)
		e.want(status, map[bool]int{true: 0, false: 14}[status == 201], "POST", "/posts/"+str(p.ID)+"/quote", b.Token, quote)
	}

	// 1. Pode postar, sem ShareExternal: não reposta de outra comunidade.
	set(0, db_enums.CommunityPermShareExternal)
	try(foreign, 403)
	// 2. ShareExternal sem poder postar: também não.
	set(db_enums.CommunityPermShareExternal, db_enums.CommunityPermPost)
	try(foreign, 403)
	// 3. As duas permissões: reposta.
	set(db_enums.CommunityPermPost|db_enums.CommunityPermShareExternal, 0)
	try(foreign, 201)
	// 4. Da própria comunidade, ShareExternal não é exigida.
	set(0, db_enums.CommunityPermShareExternal)
	try(local, 201)
}

func TestPostAncestors(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	root := testenv.NewPost(t, e.db, a, "raiz")
	mid := testenv.NewPost(t, e.db, b, "meio", testenv.ReplyTo(root))
	leaf := testenv.NewPost(t, e.db, a, "folha", testenv.ReplyTo(mid))
	url := "/posts/" + str(leaf.ID)

	for _, token := range []string{"", a.Token} {
		got := e.want(200, 0, "GET", url, token, nil)
		if str(field(got.JSON, "parent.fragments.0.content")) != "meio" || str(field(got.JSON, "parent.parent.id")) != str(root.ID) {
			t.Error(string(got.Raw))
		}
	}

	// Apagada no meio: vira marcador e a conversa continua até a raiz.
	e.db.Model(&tables.Post{}).Where("id = ?", mid.ID).Update("deleted", true)
	got := e.want(200, 0, "GET", url, a.Token, nil)
	if str(field(got.JSON, "parent.unavailable")) != "true" || str(field(got.JSON, "parent.parent.id")) != str(root.ID) ||
		strings.Contains(string(got.Raw), "meio") {
		t.Error(string(got.Raw))
	}
}

func TestCreateThread(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")

	reply := func(content string) M { return data(text(content)) }
	e.want(400, 1001, "POST", "/posts", a.Token, with(data(text("raiz")), "replies", []M{data()}))
	e.want(400, 1002, "POST", "/posts", a.Token, with(data(text("raiz")), "replies", []M{reply(strings.Repeat("é", 5001))}))

	many := make([]M, 11)
	for i := range many {
		many[i] = reply("x")
	}
	e.want(400, 1001, "POST", "/posts", a.Token, with(data(text("raiz")), "replies", many))
	full := reply(strings.Repeat("é", 5000))
	e.want(400, 1002, "POST", "/posts", a.Token, with(full, "replies", []M{full, full, reply("x")}))
	e.want(201, 0, "POST", "/posts", a.Token, with(full, "replies", []M{full, full}))

	res := e.want(201, 0, "POST", "/posts", a.Token, with(data(text("raiz")), "replies", []M{reply("um"), reply("dois")}))
	root := str(field(res.JSON, "post.id"))
	first, second := str(field(res.JSON, "post.thread.0.id")), str(field(res.JSON, "post.thread.1.id"))
	if str(field(res.JSON, "post.thread.0.parent_id")) != root || str(field(res.JSON, "post.thread.1.parent_id")) != first {
		t.Fatal(string(res.Raw))
	}

	e.want(400, 1001, "POST", "/posts", a.Token, with(data(text("c")), "parent_id", mustUint(e, root), "replies", []M{reply("x")}))

	// Na lista, o autor e quem ele respondeu vêm antes, com a linha até a última resposta dele.
	b := testenv.NewAccount(t, e.db, "bia")
	other := str(field(e.want(201, 0, "POST", "/posts", b.Token, with(reply("de bia"), "parent_id", mustUint(e, root))).JSON, "post.id"))
	res = e.want(200, 0, "GET", "/posts/"+root+"/comments", a.Token, nil)
	if str(field(res.JSON, "0.id")) != first || str(field(res.JSON, "0.thread.0.id")) != second || str(field(res.JSON, "1.id")) != other {
		t.Error(string(res.Raw))
	}

	// A apagada no meio sai e a seguinte continua na linha.
	third := str(field(e.want(201, 0, "POST", "/posts", b.Token, with(reply("pergunta"), "parent_id", mustUint(e, second))).JSON, "post.id"))
	last := str(field(e.want(201, 0, "POST", "/posts", a.Token, with(reply("resposta"), "parent_id", mustUint(e, third))).JSON, "post.id"))
	e.want(201, 0, "POST", "/posts", b.Token, with(reply("fora da linha"), "parent_id", mustUint(e, last)))
	e.db.Model(&tables.Post{}).Where("id = ?", mustUint(e, second)).Update("deleted", true)
	res = e.want(200, 0, "GET", "/posts/"+root+"/comments", a.Token, nil)
	if str(field(res.JSON, "0.thread.0.id")) != third || str(field(res.JSON, "0.thread.1.id")) != last || field(res.JSON, "0.thread.2") != nil {
		t.Error(string(res.Raw))
	}
}
