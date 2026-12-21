package search_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"

	"hauz.dev/api/routes/shared"
)

// GET /search/profiles
func searchProfiles(c *gin.Context) {
	query, limit, ok := params(c)
	if !ok {
		return
	}
	var found []db_helpers.FollowListItem
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		profile, err := viewer(c, tx)
		if err != nil {
			return err
		}
		found, err = db_helpers.SearchProfiles(profile.ID, query, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, found)
}
