package user_account

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// POST /v1/user/account/logout
// Encerra a sessão atual e apaga o cookie.
func logout(c *gin.Context) {
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		session, err := extra.SessionByCtx(c)
		if err != nil || session == nil {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		_, err = db_helpers.DeleteUserSession(session.Id, user.ID, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("token", "", -1, "/", "", extra.IsProduction, true)
	c.Status(http.StatusNoContent)
}
