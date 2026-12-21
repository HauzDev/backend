package apps_by_username_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	apps_common "hauz.dev/api/routes/apps/common"
	"hauz.dev/api/routes/shared"
)

// GET /apps/by-username/:username: perfil público do app.
func getAppByUsername(c *gin.Context) {
	username := c.Param("username")
	var app *tables.App
	canInstall := false
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		var err error
		if app, err = db_helpers.GetAppByUsername(username, tx); err != nil {
			return err
		}
		canInstall, err = apps_common.VisibleApp(c, app, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"app": app, "can_install": canInstall})
}
