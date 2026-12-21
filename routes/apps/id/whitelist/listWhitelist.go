package apps_id_whitelist_routes_group

import (
	"net/http"

	apps_common "hauz.dev/api/routes/apps/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
)

// GET /apps/:id/whitelist
func listWhitelist(c *gin.Context) {
	var out []tables.Profile
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		_, app, err := apps_common.ManageApp(c, tx)
		if err != nil {
			return err
		}
		out, err = db_helpers.ListAppWhitelist(app.ID, tx)
		return err
	})
	if err != nil {
		apps_common.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
