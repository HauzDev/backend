package user_me

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /v1/user/me/flags: só as flags de teste que a conta tem, ex.: {"chat_enabled": true}.
// Escondidas: nunca aparecem em perfis vistos por outras pessoas.
func getFlags(c *gin.Context) {
	out := map[string]bool{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		if user.ProfileID == nil {
			return nil
		}
		flags, err := db_helpers.ListProfileBetaFlags(*user.ProfileID, tx)
		for _, f := range flags {
			out[strings.ToLower(string(f))] = true
		}
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
