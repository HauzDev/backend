package oauth2_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	oauth2common "hauz.dev/api/routes/oauth2/common"
)

// POST /v1/oauth2/revoke (RFC 7009)
// Revogar um refresh token derruba também os access tokens dele. Token desconhecido responde 200.
func revoke(c *gin.Context) {
	f, ok := form(c)
	if !ok {
		return
	}
	app, ok := client(c, f)
	if !ok {
		return
	}
	if f.Get("token") == "" {
		oauth2common.OAuthFail(c, http.StatusBadRequest, "invalid_request")
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		tP, err := db_helpers.GetOAuthTokenByHash(extra.Sha256(f.Get("token")), app.ID, tx)
		if err != nil || tP.Hash == "" {
			return err
		}
		t := *tP
		if t.Kind == db_helpers.OAuthRefresh {
			return db_helpers.RevokeOAuthFamily(t.FamilyID, tx)
		}
		return db_helpers.RevokeOAuthToken(t.Hash, tx)
	})
	if err != nil {
		oauth2common.OAuthFail(c, http.StatusServiceUnavailable, "server_error")
		return
	}
	c.Status(http.StatusOK)
}
