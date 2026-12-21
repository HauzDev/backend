package user_sessions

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

// DELETE /user/sessions (todas menos a atual)
func deleteOthers(c *gin.Context) {
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		token, err := extra.SessionByCtx(c)
		if err != nil || token == nil {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}

		return db_helpers.DeleteOtherSessions(user.ID, token.Id, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
