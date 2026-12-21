package moderation_users_username_invites_routes_group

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

// POST /moderation/users/:username/invites {quantity} (Admin)
func createUserInvites(c *gin.Context) {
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
		user, profile, err := guard.InviteOwner(c, tx)
		if err != nil {
			return err
		}
		if invites, err = db_helpers.CreateInvites([]uint64{user.ID}, quantity, tx); err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "invites_created", tables.AuditDetails{TargetUserID: &user.ID, TargetUsername: profile.Username, Quantity: &quantity})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"created": len(invites)})
}
