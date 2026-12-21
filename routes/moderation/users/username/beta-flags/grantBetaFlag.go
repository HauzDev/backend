package moderation_users_username_beta_flags_routes_group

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

// PUT /moderation/users/:username/beta-flags/:flag (Admin)
func grantBetaFlag(c *gin.Context) {
	flag, ok := guard.BetaFlagParam(c)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin)
		if err != nil {
			return err
		}
		profile, err := guard.BetaFlagTarget(c, tx)
		if err != nil {
			return err
		}
		if err := db_helpers.AddProfileBetaFlag(profile.ID, flag, tx); err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "beta_flag_granted", tables.AuditDetails{TargetProfileID: &profile.ID, TargetUsername: profile.Username, BetaFlag: string(flag)})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
