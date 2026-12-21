package oauth2_apps_routes_group

import (
	"net/http"
	"strings"

	oauth2common "hauz.dev/api/routes/oauth2/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// POST /v1/oauth2/apps
func createApp(c *gin.Context) {
	var body oauth2common.AppBody
	if !shared.BindJSON(c, &body) {
		return
	}
	if body.Username == nil || body.Confidential == nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	if !extra.ValidateUsername(*body.Username) || extra.IsUsernameBlocked(*body.Username) {
		shared.Fail(c, http.StatusBadRequest, oauth2common.AppInvalidUsername)
		return
	}
	app := tables.OAuthApp{Username: *body.Username, LcUsername: strings.ToLower(*body.Username), Confidential: *body.Confidential}
	if code := body.Apply(&app); code != 0 {
		shared.Fail(c, http.StatusBadRequest, code)
		return
	}
	var secret string
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, _, err := shared.AuthProfile(c, tx)
		if err != nil {
			return err
		}
		// Trava a conta para o limite valer mesmo com pedidos simultâneos.
		owned, err := db_helpers.LockUserAndCountOAuthApps(user.ID, tx)
		if err != nil {
			return err
		}
		if owned >= oauth2common.MaxAppsPerAccount {
			return shared.Err(http.StatusForbidden, oauth2common.AppLimit)
		}
		taken, err := db_helpers.OAuthAppUsernameTaken(app.LcUsername, tx)
		if err != nil {
			return err
		}
		if taken {
			return shared.Err(http.StatusConflict, oauth2common.AppUsernameTaken)
		}
		app.OwnerID = &user.ID
		if app.Confidential {
			if secret, app.SecretHash, err = db_helpers.NewOAuthSecret("hauz_cs_"); err != nil {
				return err
			}
		}
		return db_helpers.CreateOAuthApp(&app, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	res := gin.H{"app": oauth2common.View(app)}
	if secret != "" {
		c.Header("Cache-Control", "no-store")
		res["client_secret"] = secret // só aparece aqui e na troca
	}
	c.JSON(http.StatusCreated, res)
}
