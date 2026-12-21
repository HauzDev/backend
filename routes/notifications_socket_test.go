package routes_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestNotificationsSocket(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// O DefaultTransport dos testes bloqueia rede; este cliente só fala com o servidor local.
	client := &http.Client{Transport: &http.Transport{}}
	dial := func(token, origin string) (*websocket.Conn, *http.Response, error) {
		header := http.Header{}
		if token != "" {
			header.Set("Cookie", (&http.Cookie{Name: "token", Value: url.QueryEscape(token)}).String())
		}
		if origin != "" {
			header.Set("Origin", origin)
		}
		return websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/api/v1/user/me/notifications/ws", &websocket.DialOptions{HTTPHeader: header, HTTPClient: client})
	}
	if _, res, err := dial("", ""); err == nil || res.StatusCode != 401 {
		t.Fatal("sem login não conecta")
	}
	if _, res, err := dial(a.Token, "https://outro.example"); err == nil || res.StatusCode != 403 {
		t.Fatal("outra origem não conecta")
	}

	read := func(conn *websocket.Conn) map[string]any {
		var m map[string]any
		if err := wsjson.Read(ctx, conn, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	var sessions []*websocket.Conn
	for range 2 {
		conn, _, err := dial(a.Token, "")
		e.ok(err)
		defer conn.CloseNow()
		if m := read(conn); m["type"] != "ready" {
			t.Fatal(m)
		}
		sessions = append(sessions, conn)
	}

	e.want(200, 0, "POST", "/profiles/ana/follow", b.Token, M{})
	for _, conn := range sessions {
		m := read(conn)
		if m["type"] != "notification" || str(field(m, "notification.type")) != "FOLLOW" || str(field(m, "notification.actor.username")) != "bia" || str(m["unread"]) != "1" {
			t.Fatal(m)
		}
	}
	e.want(204, 0, "POST", "/user/me/notifications/read", a.Token, M{})
	for _, conn := range sessions {
		if m := read(conn); m["type"] != "unread" || str(m["unread"]) != "0" {
			t.Fatal(m)
		}
	}

	// Sessão apagada: o próximo aviso encerra o socket em vez de ser entregue.
	e.ok(e.db.Where("user_id = ?", a.User.ID).Delete(&tables.Session{}).Error)
	e.ok(e.db.Omit("Profile", "Actor").Create(&tables.Notification{ProfileID: a.Profile.ID, Type: db_enums.NotificationFollow, CreatedAt: time.Now()}).Error)
	for _, conn := range sessions {
		var m map[string]any
		if err := wsjson.Read(ctx, conn, &m); websocket.CloseStatus(err) != 4001 {
			t.Fatal(m, err)
		}
	}
}
