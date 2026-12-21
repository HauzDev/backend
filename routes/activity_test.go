package routes_test

import (
	"testing"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestActivity(t *testing.T) {
	e := setup(t)
	ana := testenv.NewAccount(t, e.db, "ana")
	bia := testenv.NewAccount(t, e.db, "bia")
	post := testenv.NewPost(t, e.db, bia, "oi")
	open := testenv.NewCommunity(t, e.db, bia, "aberta", db_enums.CommunityVisibilityTypePublic)
	closed := testenv.NewCommunity(t, e.db, bia, "fechada", db_enums.CommunityVisibilityTypePrivate)
	channel := testenv.Channel(t, e.db, open.ID, "geral")
	hidden := testenv.Channel(t, e.db, closed.ID, "geral")

	count := func(query string, args ...any) int64 {
		return e.count(&tables.TelemetryEvent{}, "profile_id = ? AND "+query, append([]any{ana.Profile.ID}, args...)...)
	}
	items := M{"items": []M{
		{"type": "page", "name": "settings/privacy"},
		{"type": "post", "target_id": post.ID},
		{"type": "profile", "name": "bia"},
		{"type": "community", "name": "aberta"},
		{"type": "community_channel", "target_id": channel.ID},
		// Não visíveis ou inexistentes: ignorados.
		{"type": "community", "name": "fechada"},
		{"type": "community_channel", "target_id": hidden.ID},
		{"type": "post", "target_id": 1},
		{"type": "profile", "name": "ninguem"},
	}}
	for _, event := range []string{"open", "close", "heartbeat", "heartbeat"} {
		e.want(204, 0, "POST", "/telemetry/"+event, ana.Token, items)
	}
	// O segundo heartbeat veio cedo demais.
	for _, event := range []string{"open", "close", "heartbeat"} {
		if n := count("event = ?", event); n != 5 {
			t.Errorf("%s: %d (esperado 5)", event, n)
		}
	}
	if n := count("target_type = ? AND page = ?", "page", "settings/privacy"); n != 3 {
		t.Errorf("página: %d", n)
	}

	e.want(401, 0, "POST", "/telemetry/open", "", items)
	for _, bad := range []M{
		{"items": []M{}},
		{"items": []M{{"type": "outro", "name": "x"}}},
		{"items": []M{{"type": "page", "name": "texto livre!"}}},
		{"items": []M{{"type": "post"}}},
	} {
		e.want(400, 0, "POST", "/telemetry/open", ana.Token, bad)
	}

	e.want(204, 0, "DELETE", "/user/profile/history", ana.Token, nil)
	if n := count("target_type = ?", "post"); n != 0 {
		t.Errorf("histórico: %d", n)
	}

	e.want(200, 0, "PATCH", "/user/me/privacy", ana.Token, M{"telemetry_activity": false})
	e.want(204, 0, "POST", "/telemetry/open", ana.Token, items)
	if n := count("1 = 1"); n != 0 {
		t.Errorf("desligada: %d registros", n)
	}
}
