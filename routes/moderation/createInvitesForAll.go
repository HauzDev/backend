package moderation_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// POST /moderation/invites {quantity} (Admin): para todas as contas ativas, ou seja,
// com convite usado, sem suspensão ou banimento em vigor e com atividade na última semana
// (login, navegação ou post).
func createInvitesForAll(c *gin.Context) {
	quantity, ok := guard.InviteQuantity(c)
	if !ok {
		return
	}
	var invites []tables.Invite
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin)
		if err != nil {
			return err
		}
		ids, err := db_helpers.ListActiveUserIDsForInvites(tx)
		if err != nil {
			return err
		}
		if invites, err = db_helpers.CreateInvites(ids, quantity, tx); err != nil {
			return err
		}
		users := len(ids)
		return guard.Audit(tx, actor.ID, "invites_created_for_all", tables.AuditDetails{UserCount: &users, Quantity: &quantity})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"created": len(invites)})
}
