package user_me_trusted_domains

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

type trustedDomainBody struct {
	Domain string `json:"domain"`
}

// POST /v1/user/me/trusted-domains
func addTrustedDomain(c *gin.Context) {
	var body trustedDomainBody
	if !shared.BindJSON(c, &body) {
		return
	}
	domain, ok := extra.NormalizeDomain(body.Domain)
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
		err = db_helpers.AddTrustedDomain(user.ID, domain, tx)
		if errors.Is(err, db_helpers.ErrTooManyTrustedDomains) {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
