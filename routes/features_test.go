package routes_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/internal/testenv"
	"hauz.dev/api/routes/shared"
)

func TestClearReadNotifications(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	e.want(200, 0, "POST", "/profiles/ana/follow", b.Token, M{})
	c := testenv.NewAccount(t, e.db, "caio")
	e.want(200, 0, "POST", "/profiles/ana/follow", c.Token, M{})
	var first tables.Notification
	e.ok(e.db.Where("profile_id = ?", a.Profile.ID).Order("id").First(&first).Error)
	e.ok(e.db.Model(&tables.Notification{}).Where("id = ?", first.ID).Update("read_at", time.Now()).Error)
	before := e.count(&tables.Notification{}, "profile_id = ?", a.Profile.ID)
	e.want(401, 1, "DELETE", "/user/me/notifications/read", "", nil)
	e.want(204, 0, "DELETE", "/user/me/notifications/read", a.Token, nil)
	if after := e.count(&tables.Notification{}, "profile_id = ?", a.Profile.ID); after >= before || after == 0 {
		t.Errorf("antes %d, depois %d: só as lidas deviam sumir", before, after)
	}
}

func TestFeedMutes(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	c := testenv.NewAccount(t, e.db, "caio")
	e.want(200, 0, "POST", "/profiles/bia/follow", a.Token, M{})
	e.want(200, 0, "POST", "/profiles/caio/follow", a.Token, M{})
	pb := testenv.NewPost(t, e.db, b, "da bia")
	pc := testenv.NewPost(t, e.db, c, "do caio")
	ids := func() map[string]bool {
		out := map[string]bool{}
		for _, p := range e.want(200, 0, "GET", "/feed?tab=following", a.Token, nil).List() {
			out[str(field(p, "id"))] = true
		}
		return out
	}
	if got := ids(); !got[str(pb.ID)] || !got[str(pc.ID)] {
		t.Fatalf("o feed devia ter as duas: %v", got)
	}
	e.want(401, 1, "PUT", "/user/me/feed-mutes", "", M{"kind": "PROFILE", "target": "bia"})
	e.want(400, 5, "PUT", "/user/me/feed-mutes", a.Token, M{"kind": "NADA", "target": "bia"})
	e.want(404, 0, "PUT", "/user/me/feed-mutes", a.Token, M{"kind": "PROFILE", "target": "ninguem"})
	e.want(404, 0, "PUT", "/user/me/feed-mutes", a.Token, M{"kind": "PROFILE", "target": "ana"})
	e.want(204, 0, "PUT", "/user/me/feed-mutes", a.Token, M{"kind": "PROFILE", "target": "bia"})
	e.want(204, 0, "PUT", "/user/me/feed-mutes", a.Token, M{"kind": "PROFILE", "target": "bia"})
	e.want(204, 0, "PUT", "/user/me/feed-mutes", a.Token, M{"kind": "POST", "target": str(pc.ID)})
	if got := ids(); got[str(pb.ID)] || got[str(pc.ID)] {
		t.Errorf("os dois deviam sumir: %v", got)
	}
	list := e.want(200, 0, "GET", "/user/me/feed-mutes", a.Token, nil)
	if len(list.List()) != 1 || str(field(list.JSON, "0.target")) != "bia" || str(field(list.JSON, "0.kind")) != "PROFILE" {
		t.Error(string(list.Raw))
	}
	e.want(204, 0, "DELETE", "/user/me/feed-mutes/PROFILE/bia", a.Token, nil)
	if got := ids(); !got[str(pb.ID)] {
		t.Errorf("a bia devia voltar: %v", got)
	}

	// Comunidade e canal.
	com := testenv.NewCommunity(t, e.db, b, "com", db_enums.CommunityVisibilityTypePublic)
	e.want(204, 0, "PUT", "/user/me/feed-mutes", a.Token, M{"kind": "COMMUNITY", "target": "COM"})
	list = e.want(200, 0, "GET", "/user/me/feed-mutes", a.Token, nil)
	if str(field(list.JSON, "0.name")) != "com" && str(field(list.JSON, "0.name")) != "COM" {
		t.Error(string(list.Raw))
	}
	e.want(204, 0, "DELETE", "/user/me/feed-mutes/COMMUNITY/com", a.Token, nil)
	_ = com
	e.want(400, 5, "DELETE", "/user/me/feed-mutes/NADA/x", a.Token, nil)
}

func TestTermsAcceptance(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	e.ok(e.db.Model(&tables.User{}).Where("id = ?", a.User.ID).Update("terms_version", "").Error)
	me := e.want(200, 0, "GET", "/user/me", a.Token, nil)
	if field(me.JSON, "terms_accepted") != false || str(field(me.JSON, "terms_version")) != tables.CurrentTermsVersion {
		t.Error(string(me.Raw))
	}
	e.want(403, 22, "GET", "/user/me/notifications", a.Token, nil)
	e.want(409, 22, "POST", "/user/me/terms", a.Token, M{"version": "antiga"})
	e.want(204, 0, "POST", "/user/me/terms", a.Token, M{"version": tables.CurrentTermsVersion})
	e.want(200, 0, "GET", "/user/me/notifications", a.Token, nil)
	if e.count(&tables.User{}, "id = ? AND terms_accepted_at IS NOT NULL", a.User.ID) != 1 {
		t.Error("o aceite devia ter data")
	}
}

func TestDigestUnsubscribe(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	path := func(id uint64, token string) string {
		return fmt.Sprintf("/user/account/unsubscribe?u=%d&t=%s", id, token)
	}
	e.want(400, 5, "POST", path(a.User.ID, "errado"), "", nil)
	e.want(400, 5, "POST", "/user/account/unsubscribe", "", nil)
	e.want(204, 0, "POST", path(a.User.ID, shared.DigestToken(a.User.ID)), "", nil)
	if e.count(&tables.UserSettings{}, "user_id = ? AND email_digest = false", a.User.ID) != 1 {
		t.Error("o resumo devia estar cancelado")
	}
}

func TestResendWebhook(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	key := []byte("segredo-de-teste")
	t.Setenv("RESEND_WEBHOOK_SECRET", "whsec_"+base64.StdEncoding.EncodeToString(key))
	send := func(body string, stamp int64, sign bool) response {
		id, ts := "msg_1", strconv.FormatInt(stamp, 10)
		mac := hmac.New(sha256.New, key)
		mac.Write([]byte(id + "." + ts + "." + body))
		sig := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
		if !sign {
			sig = "v1,AAAA"
		}
		return e.send("POST", "/webhooks/resend", "", body, opts{headers: map[string]string{"svix-id": id, "svix-timestamp": ts, "svix-signature": sig}})
	}
	body := `{"type":"email.complained","data":{"to":["ANA@teste.dev"]}}`
	e.check(send(body, time.Now().Unix(), false), http.StatusUnauthorized, 1, "assinatura errada")
	e.check(send(body, time.Now().Add(-time.Hour).Unix(), true), http.StatusUnauthorized, 1, "fora do prazo")
	e.check(send(body, time.Now().Unix(), true), http.StatusNoContent, 0, "reclamação")
	if e.count(&tables.UserSettings{}, "user_id = ? AND email_digest = false", a.User.ID) != 1 {
		t.Error("o resumo devia estar cancelado")
	}
	e.check(send(`{"type":"contact.updated","data":{"email":"ana@teste.dev","unsubscribed":true}}`, time.Now().Unix(), true), http.StatusNoContent, 0, "contato")
	e.check(send(`{"type":"email.sent","data":{}}`, time.Now().Unix(), true), http.StatusNoContent, 0, "outro evento")
}

func TestDigestRun(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	old := time.Now().Add(-30 * 24 * time.Hour)
	e.ok(e.db.Model(&tables.User{}).Where("id = ?", a.User.ID).Update("created_at", old).Error)
	e.ok(e.db.Model(&tables.Session{}).Where("user_id = ?", a.User.ID).Update("last_used", time.Now().Add(-20*24*time.Hour)).Error)
	testenv.NewPost(t, e.db, b, "algo que vale a pena ler")
	var sent []extra.Email
	var to []string
	prev := shared.SendMail
	shared.SendMail = func(addr string, m extra.Email) error { to, sent = append(to, addr), append(sent, m); return nil }
	defer func() { shared.SendMail = prev }()
	e.ok(shared.RunDigests(time.Now()))
	if len(sent) != 1 || to[0] != "ana@teste.dev" || len(sent[0].Items) != 1 || sent[0].UnsubscribeURL == "" || sent[0].UnsubscribePostURL == "" {
		t.Fatalf("resumo errado: %+v", sent)
	}
	// Não repete antes de 2 semanas, nem para quem abriu o site há pouco.
	e.ok(shared.RunDigests(time.Now()))
	if len(sent) != 1 {
		t.Errorf("mandou de novo: %d", len(sent))
	}
}

func TestPollEndedNotification(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	p := testenv.NewPost(t, e.db, a, "", testenv.WithPoll(time.Hour))
	frag := p.Fragments[0]
	e.want(200, 0, "POST", "/posts/"+str(p.ID)+"/polls/"+str(frag.ID)+"/vote", b.Token, M{"option_id": frag.Options[1].ID})
	e.ok(db_helpers.RunPollEndings(e.db))
	if e.count(&tables.Notification{}, "type = ?", db_enums.NotificationPollEnded) != 0 {
		t.Fatal("a enquete ainda não acabou")
	}
	e.ok(e.db.Model(&tables.PostFragment{}).Where("id = ?", frag.ID).Update("ends_at", time.Now().Add(-time.Minute)).Error)
	e.ok(db_helpers.RunPollEndings(e.db))
	e.ok(db_helpers.RunPollEndings(e.db)) // só avisa uma vez
	for _, who := range []*testenv.Account{a, b} {
		var n tables.Notification
		e.ok(e.db.Where("profile_id = ? AND type = ?", who.Profile.ID, db_enums.NotificationPollEnded).First(&n).Error)
		if n.Status != db_helpers.PollResultWinner || n.Note != "b" || n.Title != "Qual?" || n.Quantity == nil || *n.Quantity != 1 {
			t.Errorf("%s: %+v", who.Name(), n)
		}
	}
	if got := e.count(&tables.Notification{}, "type = ?", db_enums.NotificationPollEnded); got != 2 {
		t.Errorf("devia ter 2 avisos, tem %d", got)
	}
}

func TestPollOutcome(t *testing.T) {
	if s, w, n := db_helpers.PollOutcome(nil); s != db_helpers.PollResultNoVotes || w != nil || n != 0 {
		t.Error(s, w, n)
	}
}

func TestInviteUsedNotification(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	e.ok(e.db.Model(&tables.Invite{}).Where("used_by_id = ?", b.User.ID).Update("owned_by_id", a.User.ID).Error)
	e.ok(db_helpers.NotifyInviteUsed(b.User.ID, b.Profile.ID, e.db))
	if e.count(&tables.Notification{}, "profile_id = ? AND type = ? AND actor_id = ?", a.Profile.ID, db_enums.NotificationInviteUsed, b.Profile.ID) != 1 {
		t.Error("o dono do convite devia ser avisado")
	}
}

func TestCommunityUnreadAndSeen(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	com := testenv.NewCommunity(t, e.db, a, "com", db_enums.CommunityVisibilityTypePublic)
	testenv.Join(t, e.db, com.ID, b)
	var ch tables.CommunityChannel
	e.ok(e.db.Where("community_id = ? AND type = ?", com.ID, db_enums.CommunityChannelTypeForum).First(&ch).Error)
	testenv.NewPost(t, e.db, a, "novidade", testenv.InChannel(ch))
	unread := func() bool {
		for _, c := range e.want(200, 0, "GET", "/communities", b.Token, nil).List() {
			if str(field(c, "name")) == "com" {
				return field(c, "unread") == true
			}
		}
		t.Fatal("comunidade fora da lista")
		return false
	}
	if !unread() {
		t.Error("devia ter novidade")
	}
	e.want(401, 1, "POST", "/communities/com/seen", "", M{})
	e.want(204, 0, "POST", "/communities/com/seen", b.Token, M{})
	if unread() {
		t.Error("devia estar lida")
	}
}

func TestEmailPreferences(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	got := e.want(200, 0, "PATCH", "/user/me/notifications", a.Token, M{"email_moderation": true})
	if field(got.JSON, "email_moderation") != true || field(got.JSON, "email_invites") != false || field(got.JSON, "email_important") != true {
		t.Error(string(got.Raw))
	}
	got = e.want(200, 0, "PATCH", "/user/me/notifications", a.Token, M{"email_moderation": false})
	if field(got.JSON, "email_important") != false {
		t.Error("sem nenhum, o geral devia desligar: " + string(got.Raw))
	}
	got = e.want(200, 0, "PATCH", "/user/me/notifications", a.Token, M{"email_important": true, "email_digest": false})
	if field(got.JSON, "email_invites") != true || field(got.JSON, "email_digest") != false {
		t.Error(string(got.Raw))
	}
}
