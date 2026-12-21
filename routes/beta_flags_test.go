package routes_test

import (
	"testing"

	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/internal/testenv"
)

func TestBetaFlags(t *testing.T) {
	e := setup(t)
	ana := testenv.NewAccount(t, e.db, "ana")
	bia := testenv.NewAccount(t, e.db, "bia")
	mod := staffAccount(e, "moder", db_enums.UserRoleModerator)
	admin := staffAccount(e, "adm", db_enums.UserRoleAdmin)

	// Só Admin mexe.
	e.want(401, 1, "GET", "/moderation/beta-flags", "", nil)
	e.want(403, 17, "GET", "/moderation/beta-flags", mod.Token, nil)
	e.want(403, 17, "PUT", "/moderation/users/ana/beta-flags/CHAT_ENABLED", mod.Token, nil)
	e.want(403, 17, "PUT", "/moderation/beta-flags/CHAT_ENABLED", ana.Token, nil)

	// Escondida: o perfil começa sem flags e ninguém além do dono as vê.

	e.want(400, 0, "PUT", "/moderation/users/ana/beta-flags/NAO_EXISTE", admin.Token, nil)
	e.want(404, 1001, "PUT", "/moderation/users/ninguem/beta-flags/CHAT_ENABLED", admin.Token, nil)
	e.want(204, 0, "PUT", "/moderation/users/ana/beta-flags/CHAT_ENABLED", admin.Token, nil)
	e.want(204, 0, "PUT", "/moderation/users/ana/beta-flags/CHAT_ENABLED", admin.Token, nil) // repetir não quebra
	if got := e.want(200, 0, "GET", "/user/me/flags", ana.Token, nil); field(got.JSON, "chat_enabled") != true {
		t.Error(string(got.Raw))
	}
	if got := e.want(200, 0, "GET", "/user/me/flags", bia.Token, nil); len(got.JSON.(map[string]any)) != 0 {
		t.Error(string(got.Raw))
	}
	if got := e.want(200, 0, "GET", "/profiles/ana", bia.Token, nil); field(got.JSON, "beta_flags") != nil {
		t.Error("flags vazaram no perfil público", string(got.Raw))
	}
	if got := e.want(200, 0, "GET", "/moderation/users/ana/beta-flags", admin.Token, nil); len(got.List()) != 1 {
		t.Error(string(got.Raw))
	}

	// Todos.
	e.want(200, 0, "PUT", "/moderation/beta-flags/CHAT_ENABLED", admin.Token, nil)
	if got := e.want(200, 0, "GET", "/user/me/flags", bia.Token, nil); field(got.JSON, "chat_enabled") != true {
		t.Error(string(got.Raw))
	}
	if got := e.want(200, 0, "GET", "/moderation/beta-flags", admin.Token, nil); str(field(got.JSON, "0.flag")) != "CHAT_ENABLED" || str(field(got.JSON, "0.count")) != "4" {
		t.Error(string(got.Raw))
	}
	e.want(200, 0, "DELETE", "/moderation/beta-flags/CHAT_ENABLED", admin.Token, nil)
	if got := e.want(200, 0, "GET", "/user/me/flags", ana.Token, nil); len(got.JSON.(map[string]any)) != 0 {
		t.Error(string(got.Raw))
	}

	// Um só.
	e.want(204, 0, "PUT", "/moderation/users/bia/beta-flags/CHAT_ENABLED", admin.Token, nil)
	e.want(204, 0, "DELETE", "/moderation/users/bia/beta-flags/CHAT_ENABLED", admin.Token, nil)
	if got := e.want(200, 0, "GET", "/user/me/flags", bia.Token, nil); len(got.JSON.(map[string]any)) != 0 {
		t.Error(string(got.Raw))
	}
}
