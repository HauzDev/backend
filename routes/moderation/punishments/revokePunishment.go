package moderation_punishments_routes_group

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

// DELETE /moderation/punishments/:id (revogar um BAN exige Admin)
func revokePunishment(c *gin.Context) {
	id, ok := shared.ParamID(c, "id", guard.TargetNotFound)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, err := guard.RequireStaff(c, tx, db_enums.UserRoleModerator)
		if err != nil {
			return err
		}
		pP, err := db_helpers.GetPunishmentByID(id, tx)
		if err != nil {
			return err
		}
		p := *pP
		if p.ID == 0 {
			return shared.Err(http.StatusNotFound, guard.TargetNotFound)
		}
		if p.RevokedAt != nil {
			return shared.Err(http.StatusConflict, guard.InvalidState)
		}
		target, err := db_helpers.GetUserByID(p.UserID, tx)
		if err != nil {
			return err
		}
		if target.Role >= actor.Role || (p.Type == db_enums.PunishmentBan && actor.Role < uint64(db_enums.UserRoleAdmin)) {
			return shared.Err(http.StatusForbidden, guard.AboveYou)
		}
		if err := db_helpers.RevokePunishment(id, actor.ID, tx); err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "punishment_revoked", tables.AuditDetails{PunishmentID: &id, TargetUserID: &target.ID})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
