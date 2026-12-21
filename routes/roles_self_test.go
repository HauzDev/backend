package routes_test

import (
	"testing"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

// Ao tirar um cargo de si mesmo, ninguém pode perder o que os outros cargos não cobrem.
func TestRemoveOwnRole(t *testing.T) {
	w := newWorld(t)
	add := func(name string, position uint8, perms db_enums.CommunityPerm, a *testenv.Account) M {
		r := tables.CommunityRole{CommunityID: w.c.ID, Name: name, Position: position, Permissions: perms}
		w.ok(w.db.Omit("Community").Create(&r).Error)
		w.ok(w.db.Omit("Community", "Profile", "CommunityRole").Create(&tables.CommunityMemberRole{CommunityID: w.c.ID, ProfileID: a.Profile.ID, CommunityRoleID: r.ID}).Error)
		return M{"role_id": r.ID}
	}
	const url = "/communities/com/members/moder/roles"
	only := add("so-este", 50, db_enums.CommunityPermAdmin, w.mod)
	empty := add("vazio", 51, 0, w.mod)
	w.want(403, 14, "DELETE", url, w.mod.Token, only)
	w.want(204, 0, "DELETE", url, w.mod.Token, empty)

	// Quem tem Admin por outro cargo não perde nada.
	spare := add("sobra", 52, db_enums.CommunityPermPost, w.owner)
	w.want(204, 0, "DELETE", "/communities/com/members/dona/roles", w.owner.Token, spare)
}
