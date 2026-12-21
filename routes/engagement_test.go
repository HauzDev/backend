package routes_test

import (
	"strings"
	"testing"

	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/internal/testenv"
)

func TestCommunityEngagement(t *testing.T) {
	w := newWorld(t)
	ch := testenv.Channel(t, w.db, w.c.ID, "geral")
	base := "/communities/com"
	post := M{"community": "com", "channel_id": ch.ID, "data": []M{{"type": "TEXT", "content": "oi"}}}

	// Regras: obrigam o aceite, e de novo quando mudam.
	rules := []M{{"title": "Respeito", "description": "Seja gentil", "subrules": []M{{"title": "Sem ofensas"}}}}
	w.want(403, 14, "PUT", base+"/rules", w.member.Token, M{"rules": rules})
	w.want(204, 0, "PUT", base+"/rules", w.owner.Token, M{"rules": rules})
	w.want(403, 1007, "POST", "/posts", w.member.Token, post)
	w.want(409, 1002, "POST", base+"/rules/accept", w.member.Token, M{"community_version": 9})
	w.want(204, 0, "POST", base+"/rules/accept", w.member.Token, M{"community_version": 1, "channel_id": ch.ID})
	w.want(201, 0, "POST", "/posts", w.member.Token, post)
	w.want(204, 0, "PUT", base+"/rules", w.owner.Token, M{"channel_id": ch.ID, "rules": rules})
	w.want(403, 1007, "POST", "/posts", w.member.Token, post)
	res := w.want(200, 0, "GET", base+"/rules?channel_id="+str(ch.ID), w.member.Token, nil)
	if !strings.Contains(string(res.Raw), "Sem ofensas") {
		t.Error("subregra sumiu:", string(res.Raw))
	}

	// Canal com conteúdo não visto, até a visita.
	list := w.want(200, 0, "GET", base+"/channels", w.owner.Token, nil)
	if !strings.Contains(string(list.Raw), `"unread":true`) {
		t.Error("canal deveria ter novidade")
	}
	w.want(204, 0, "POST", base+"/channels/"+str(ch.ID)+"/seen", w.owner.Token, M{})
	list = w.want(200, 0, "GET", base+"/channels", w.owner.Token, nil)
	if strings.Contains(string(list.Raw), `"unread":true`) {
		t.Error("canal visitado continua com novidade")
	}

	// Barra de membros, status e conquistas.
	w.want(204, 0, "PUT", "/user/me/status", w.member.Token, M{"status": "dnd"})
	if got := w.want(200, 0, "GET", "/user/me/status", w.member.Token, nil); str(field(got.JSON, "status")) != "dnd" {
		t.Error(string(got.Raw))
	}
	side := w.want(200, 0, "GET", base+"/sidebar?channel_id="+str(ch.ID), w.member.Token, nil)
	if str(field(side.JSON, "online")) != "0" || str(field(side.JSON, "online_only")) != "false" {
		t.Error("barra:", string(side.Raw))
	}
	// Presença individual de quem está conectado: não vai para visitante.
	if err := db_helpers.TouchPresence(w.member.Profile.ID, w.db); err != nil {
		t.Fatal(err)
	}
	seen := w.want(200, 0, "GET", base+"/sidebar", w.owner.Token, nil)
	if !strings.Contains(string(seen.Raw), `"presence":"dnd"`) {
		t.Error("presença sumiu:", string(seen.Raw))
	}
	anon := w.want(200, 0, "GET", base+"/sidebar", "", nil)
	if strings.Contains(string(anon.Raw), `"presence":"dnd"`) {
		t.Error("presença exposta:", string(anon.Raw))
	}
	ach := w.want(200, 0, "GET", "/profiles/membro/achievements", w.member.Token, nil)
	if strings.Count(string(ach.Raw), `"key"`) != 116 || !strings.Contains(string(ach.Raw), `"unlocked_at"`) {
		t.Error("conquistas:", string(ach.Raw))
	}
	// Escondidas: os outros recebem lista vazia, o dono continua vendo.
	w.want(200, 0, "PATCH", "/user/profile/privacy", w.member.Token, M{"hide_achievements": true})
	if got := w.want(200, 0, "GET", "/profiles/membro/achievements", w.owner.Token, nil); len(got.List()) != 0 {
		t.Error("conquistas expostas:", string(got.Raw))
	}
	if got := w.want(200, 0, "GET", "/profiles/membro/achievements", w.member.Token, nil); len(got.List()) == 0 {
		t.Error("dono perdeu as conquistas")
	}
	w.want(200, 0, "GET", "/profiles/membro/xp", w.owner.Token, nil)
	w.want(200, 0, "GET", "/profiles/membro", w.owner.Token, nil)
	w.want(200, 0, "GET", "/profiles/membro/posts?type=comment", w.owner.Token, nil)

	// Busca e abas do feed.
	found := w.want(200, 0, "GET", "/communities/search?q=com", w.owner.Token, nil)
	if !strings.Contains(string(found.Raw), `"active_members"`) {
		t.Error("busca sem ativos:", string(found.Raw))
	}
	for _, tab := range []string{"", "following", "friends", "communities"} {
		w.want(200, 0, "GET", "/feed?tab="+tab, w.owner.Token, nil)
	}
}
