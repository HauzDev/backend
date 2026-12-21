package oauth2_apps_id_routes_group

import (
	"net/http"

	oauth2common "hauz.dev/api/routes/oauth2/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// DELETE /v1/oauth2/apps/:id
// Revoga tudo. O username continua ocupado para sempre.
func deleteApp(c *gin.Context) {
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		app, err := oauth2common.OwnApp(c, tx)
		if err != nil {
			return err
		}
		if err := db_helpers.SoftDeleteOAuthApp(app.ID, tx); err != nil {
			return err
		}
		return db_helpers.RevokeOAuthGrant(0, app.ID, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
