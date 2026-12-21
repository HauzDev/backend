package profiles_username_route_group

import (
	"net/http"

	profiles_username_common "hauz.dev/api/routes/profiles/username/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /profiles/:username/xp
func getProfileXP(c *gin.Context) {
	username := c.Param("username")

	var xp interface{}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		target, err := db_helpers.GetProfileByUsername(username, tx)
		if err != nil {
			return err
		}
		if target == nil {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}

		if _, err = db_helpers.EvaluateAchievements(target.ID, tx); err != nil {
			return err
		}
		xp, err = db_helpers.GetProfileXP(target.ID, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, xp)
}
