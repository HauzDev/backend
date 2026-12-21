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

// POST /v1/oauth2/apps/:id/secret
// Troca o client_secret; o anterior para de valer na hora.
func rotateSecret(c *gin.Context) {
	var secret string
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		app, err := oauth2common.OwnApp(c, tx)
		if err != nil {
			return err
		}
		if !app.Confidential {
			return shared.Err(http.StatusBadRequest, oauth2common.AppPublic)
		}
		var hash string
		if secret, hash, err = db_helpers.NewOAuthSecret("hauz_cs_"); err != nil {
			return err
		}
		return db_helpers.SetOAuthAppSecret(app.ID, hash, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"client_secret": secret})
}
