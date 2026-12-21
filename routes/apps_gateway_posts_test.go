package routes_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

// O app só recebe postagens e comentários da comunidade depois de se inscrever, e só das flags pedidas.
func TestAppGatewayCommunityPosts(t *testing.T) {
	e := setup(t)
	dona := testenv.NewAccount(t, e.db, "dona")
	org := testenv.NewOrg(t, e.db, dona, "empresa")
	created := e.want(201, 0, "POST", "/organizations/"+str(org.Organization.ID)+"/apps", dona.Token, M{"username": "robo", "name": "Robô", "public": true})
	appID := str(field(created.JSON, "app.id"))
	c := testenv.NewCommunity(t, e.db, dona, "sala", db_enums.CommunityVisibilityTypePublic)
	general := testenv.Channel(t, e.db, c.ID, "geral")

	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := &http.Client{Transport: &http.Transport{}}
	header := http.Header{}
	header.Set("Authorization", created.Str("token"))
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/api/v1/apps/gateway", &websocket.DialOptions{HTTPHeader: header, HTTPClient: client})
	e.ok(err)
	defer conn.CloseNow()
	next := func() map[string]any {
		var m map[string]any
		e.ok(wsjson.Read(ctx, conn, &m))
		return m
	}
	if next()["type"] != "ready" {
		t.Fatal("ready")
	}

	// Flag inválida.
	e.ok(wsjson.Write(ctx, conn, M{"type": "subscribe_posts", "events": 4}))
	if m := next(); m["type"] != "error" || m["code"] != float64(1) {
		t.Fatal("flag inválida:", m)
	}
	// Instala depois de pedir: a inscrição é global e vale para comunidades novas.
	e.ok(wsjson.Write(ctx, conn, M{"type": "subscribe_posts", "events": 1}))
	if m := next(); m["type"] != "subscribed" || m["scope"] != "posts" {
		t.Fatal(m)
	}
	e.want(204, 0, "POST", "/communities/sala/apps/"+appID, dona.Token, M{})
	e.ok(wsjson.Write(ctx, conn, M{"type": "subscribe_posts", "events": 1}))
	if m := next(); m["type"] != "subscribed" {
		t.Fatal(m)
	}
	body := with(data(text("olá")), "community", "sala", "channel_id", general.ID)
	post := e.want(201, 0, "POST", "/posts", dona.Token, body)
	e.want(201, 0, "POST", "/posts", dona.Token, with(body, "parent_id", mustUint(e, str(field(post.JSON, "post.id")))))
	m := next()
	if m["type"] != "post" || m["event"] != "POST_CREATED" || m["community"] != "sala" {
		t.Fatal(m)
	}

	// Trocando para COMMENT_CREATED, o comentário chega.
	e.ok(wsjson.Write(ctx, conn, M{"type": "subscribe_posts", "events": 2}))
	if next()["type"] != "subscribed" {
		t.Fatal("subscribed")
	}
	e.want(201, 0, "POST", "/posts", dona.Token, body)
	e.want(201, 0, "POST", "/posts", dona.Token, with(body, "parent_id", mustUint(e, str(field(post.JSON, "post.id")))))
	if m := next(); m["event"] != "COMMENT_CREATED" {
		t.Fatal(m)
	}

	// Notificações só chegam das flags pedidas (MENTION = 1<<9, LIKE = 1<<10).
	var profileID uint64
	e.ok(e.db.Raw("SELECT profile_id FROM apps WHERE id = ?", appID).Scan(&profileID).Error)
	notify := func(kind string) {
		e.ok(e.db.Create(&tables.Notification{ProfileID: profileID, Type: db_enums.NotificationType(kind)}).Error)
	}
	notify("MENTION") // Sem inscrição: nada chega
	e.ok(wsjson.Write(ctx, conn, M{"type": "subscribe_notifications", "events": uint64(1) << 40}))
	if m := next(); m["type"] != "error" || m["code"] != float64(1) {
		t.Fatal(m)
	}
	e.ok(wsjson.Write(ctx, conn, M{"type": "subscribe_notifications", "events": uint64(1) << 10}))
	if m := next(); m["type"] != "subscribed" || m["scope"] != "notifications" {
		t.Fatal(m)
	}
	notify("MENTION")
	notify("LIKE")
	if m := next(); m["type"] != "notification" || m["notification"].(map[string]any)["type"] != "LIKE" {
		t.Fatal(m)
	}
}
