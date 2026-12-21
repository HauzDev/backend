package moderation_users_username_invites_routes_group

import (
	"net/http"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// DELETE /moderation/users/:username/invites/:id (Admin)
// Revoga o convite de vez, junto com o código. Convites já usados não podem ser revogados.
func revokeUserInvite(c *gin.Context) {
	id, ok := shared.ParamID(c, "id", guard.TargetNotFound)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin)
		if err != nil {
			return err
		}
		user, profile, err := guard.InviteOwner(c, tx)
		if err != nil {
			return err
		}
		affected, err := db_helpers.RevokeOwnInvite(id, user.ID, tx)
		if err != nil {
			return err
		}
		if affected == 0 {
			n, err := db_helpers.CountOwnInvite(id, user.ID, tx)
			if err != nil {
				return err
			}
			if n == 0 {
				return shared.Err(http.StatusNotFound, guard.TargetNotFound)
			}
			return shared.Err(http.StatusConflict, guard.InvalidState)
		}
		return guard.Audit(tx, actor.ID, "invite_revoked", tables.AuditDetails{TargetUserID: &user.ID, TargetUsername: profile.Username, InviteID: &id})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
