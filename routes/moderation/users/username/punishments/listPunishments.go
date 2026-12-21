package moderation_users_username_punishments_routes_group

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

// GET /moderation/users/:username/punishments
func listPunishments(c *gin.Context) {
	page, limit := shared.Page(c)
	punishments := []tables.UserPunishment{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleModerator); err != nil {
			return err
		}
		profile, err := db_helpers.GetProfileByUsername(c.Param("username"), tx)
		if err != nil {
			return err
		}
		if profile == nil {
			return shared.Err(http.StatusNotFound, guard.TargetNotFound)
		}

		punishments, err = db_helpers.ListProfilePunishments(profile.ID, page, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, punishments)
}
