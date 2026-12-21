package user_me_apps

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// DELETE /v1/user/me/apps/:id: revoga o app (id = client_id).
func revokeAuthorizedApp(c *gin.Context) {
	appID, ok := shared.ParamID(c, "id", api_errors.MissingArgs)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}
		return db_helpers.RevokeOAuthGrant(user.ID, appID, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
