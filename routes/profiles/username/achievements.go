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

// GET /profiles/:username/achievements
// Escondidas (hide_achievements): os outros recebem a lista vazia.
// O progresso das não desbloqueadas revela a navegação: só o dono vê.
func listAchievements(c *gin.Context) {
	var achievements []db_helpers.Achievement
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		target, err := db_helpers.GetProfileByUsername(c.Param("username"), tx)
		if err != nil {
			return err
		}
		if target == nil {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
		own := user.ProfileID != nil && *user.ProfileID == target.ID
		if target.HideAchievements && !own {
			achievements = []db_helpers.Achievement{}
			return nil
		}
		if achievements, err = db_helpers.EvaluateAchievements(target.ID, tx); err != nil {
			return err
		}
		if !own {
			for i := range achievements {
				achievements[i].Progress = nil
			}
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, achievements)
}
