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

	"hauz.dev/api/internal/testenv"
)

func TestCommunitySocket(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	e.want(200, 0, "POST", "/communities/sala", a.Token, M{"preset": "BASIC"})
	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	client := &http.Client{Transport: &http.Transport{}}
	dial := func(token string) (*websocket.Conn, *http.Response, error) {
		header := http.Header{}
		if token != "" {
			header.Set("Cookie", (&http.Cookie{Name: "token", Value: url.QueryEscape(token)}).String())
		}
		return websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+"/api/v1/communities/sala/ws", &websocket.DialOptions{HTTPHeader: header, HTTPClient: client})
	}
	if _, res, err := dial(""); err == nil || res.StatusCode != 401 {
		t.Fatal("sem login não conecta")
	}
	conn, _, err := dial(a.Token)
	e.ok(err)
	defer conn.CloseNow()

	// until lê até chegar o aviso esperado.
	until := func(kind string) {
		for {
			var m map[string]any
			if err := wsjson.Read(ctx, conn, &m); err != nil {
				t.Fatal(kind, err)
			}
			if m["kind"] == kind || (kind == "" && m["type"] == "ready") {
				return
			}
		}
	}
	until("")
	e.want(201, 0, "POST", "/communities/sala/channels", a.Token, M{"name": "novo", "type": 1})
	until("channels")
	e.want(204, 0, "POST", "/communities/sala/join", b.Token, M{})
	until("members")
	e.ok(e.db.Exec("UPDATE profiles SET name = 'Bia B' WHERE id = ?", b.Profile.ID).Error)
	until("members")
	e.ok(e.db.Exec("INSERT INTO profile_presences (profile_id, status, seen_at) VALUES (?, 'available', now())", b.Profile.ID).Error)
	until("presence")
}
