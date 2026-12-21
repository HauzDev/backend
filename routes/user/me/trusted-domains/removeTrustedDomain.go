package user_me_trusted_domains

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

// DELETE /v1/user/me/trusted-domains/:domain
func removeTrustedDomain(c *gin.Context) {
	domain, ok := extra.NormalizeDomain(c.Param("domain"))
	if !ok {
		shared.FailErr(c, shared.Err(http.StatusBadRequest, api_errors.MissingArgs))
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		return db_helpers.RemoveTrustedDomain(user.ID, domain, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
