package oauth2_routes_group

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	oauth2common "hauz.dev/api/routes/oauth2/common"
)

// POST /v1/oauth2/token
func token(c *gin.Context) {
	f, ok := form(c)
	if !ok {
		return
	}
	app, ok := client(c, f)
	if !ok {
		return
	}
	var grant func(*tables.OAuthApp, url.Values, *gorm.DB) (tokenResult, error)
	switch f.Get("grant_type") {
	case "authorization_code":
		grant = exchangeCode
	case "refresh_token":
		grant = refreshToken
	case "":
		oauth2common.OAuthFail(c, http.StatusBadRequest, "invalid_request")
		return
	default:
		oauth2common.OAuthFail(c, http.StatusBadRequest, "unsupported_grant_type")
		return
	}
	var res tokenResult
	// Erros do protocolo vão em res.err e a transação é confirmada: a revogação por reuso precisa ficar.
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		var err error
		res, err = grant(app, f, tx)
		return err
	})
	if err != nil {
		oauth2common.OAuthFail(c, http.StatusInternalServerError, "server_error")
		return
	}
	if res.err != "" {
		oauth2common.OAuthFail(c, http.StatusBadRequest, res.err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	c.JSON(http.StatusOK, gin.H{
		"access_token":  res.access,
		"token_type":    "Bearer",
		"expires_in":    int(db_helpers.OAuthAccessTTL.Seconds()),
		"refresh_token": res.refresh,
		"scope":         res.scope,
	})
}
