package oauth2_apps_id_routes_group

import (
	"net/http"

	oauth2common "hauz.dev/api/routes/oauth2/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared"
)

// GET /v1/oauth2/apps/:id
func getApp(c *gin.Context) {
	var app *tables.OAuthApp
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		var err error
		app, err = oauth2common.OwnApp(c, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, oauth2common.View(*app))
}
