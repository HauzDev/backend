package search_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared"
)

// GET /search/comments
func searchComments(c *gin.Context) {
	where, limit, ok := scope(c)
	if !ok {
		return
	}
	var found []tables.Post
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		profile, err := viewer(c, tx)
		if err != nil {
			return err
		}
		found, err = db_helpers.SearchComments(profile, where, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, found)
}
