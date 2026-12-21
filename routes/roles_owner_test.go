package routes_test

import (
	"fmt"
	"testing"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
)

// No cargo do dono, só o dono altera, e apenas a cor e a exibição separada.
func TestUpdateOwnerRole(t *testing.T) {
	w := newWorld(t)
	var owner tables.CommunityRole
	w.ok(w.db.Where("community_id = ? AND position = ?", w.c.ID, db_enums.CommunityRoleOwner).First(&owner).Error)
	url := fmt.Sprintf("/communities/com/roles/%d", owner.ID)

	w.want(403, 14, "PATCH", url, w.mod.Token, M{"color": 1})
	w.want(404, 5, "PATCH", url, w.owner.Token, M{"name": "Rei"})
	w.want(200, 0, "PATCH", url, w.owner.Token, M{"color": 1, "hoist": true})
}
