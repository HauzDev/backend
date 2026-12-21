package oauth2_apps_id_routes_group

import (
	"net/http"

	oauth2common "hauz.dev/api/routes/oauth2/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared"
)

// PATCH /v1/oauth2/apps/:id
func patchApp(c *gin.Context) {
	var body oauth2common.AppBody
	if !shared.BindJSON(c, &body) {
		return
	}
	if body.Username != nil || body.Confidential != nil {
		shared.Fail(c, http.StatusBadRequest, oauth2common.AppImmutableField)
		return
	}
	var app *tables.OAuthApp
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		var err error
		if app, err = oauth2common.OwnApp(c, tx); err != nil {
			return err
		}
		if code := body.Apply(app); code != 0 {
			return shared.Err(http.StatusBadRequest, code)
		}
		return db_helpers.SaveOAuthApp(app, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, oauth2common.View(*app))
}
