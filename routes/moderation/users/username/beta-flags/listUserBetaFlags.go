package moderation_users_username_beta_flags_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// GET /moderation/users/:username/beta-flags (Admin)
func listUserBetaFlags(c *gin.Context) {
	var flags []db_enums.BetaFlag
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin); err != nil {
			return err
		}
		profile, err := guard.BetaFlagTarget(c, tx)
		if err != nil {
			return err
		}
		flags, err = db_helpers.ListProfileBetaFlags(profile.ID, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, flags)
}
