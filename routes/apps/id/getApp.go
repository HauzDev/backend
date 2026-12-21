package apps_id_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	apps_common "hauz.dev/api/routes/apps/common"
	"hauz.dev/api/routes/shared"
)

// GET /apps/:id: perfil público do app.
func getApp(c *gin.Context) {
	appID, ok := shared.ParamID(c, "id", api_errors.InvalidApp)
	if !ok {
		return
	}
	var app *tables.App
	canInstall := false
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		var err error
		if app, err = db_helpers.GetAppByID(appID, tx); err != nil {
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
