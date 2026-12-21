package apps_id_whitelist_routes_group

import (
	"net/http"

	apps_common "hauz.dev/api/routes/apps/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// PUT /apps/:id/whitelist/:username
func addWhitelist(c *gin.Context) {
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		_, app, err := apps_common.ManageApp(c, tx)
		if err != nil {
			return err
		}
		target, err := db_helpers.GetUserByProfileUsername(c.Param("username"), tx)
		if err != nil {
			return err
		}
		if target == nil || target.IsApp {
			return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
		}
		return db_helpers.AddAppWhitelist(app.ID, target.ID, tx)
	})
	if err != nil {
		apps_common.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
