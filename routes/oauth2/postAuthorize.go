package oauth2_routes_group

import (
	"mime"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// POST /v1/oauth2/authorize  { ...mesmos parâmetros, "approve": true|false }
func postAuthorize(c *gin.Context) {
	// Exigir JSON impede que um formulário de outro site (ou subdomínio) autorize um app.
	if t, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type")); t != "application/json" {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	var body struct {
		authorizeParams
		Approve *bool `json:"approve"`
	}
	if !shared.BindJSON(c, &body) {
		return
	}
	if body.Approve == nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	var redirectTo string
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}
		if code, err := db_helpers.LoginBlock(user.ID, tx); err != nil {
			return err
		} else if code != 0 {
			return shared.Err(http.StatusForbidden, code)
		}
		a, err := body.check(tx)
		if err != nil {
			return err
		}
		if a.oauthErr == "" && !*body.Approve {
			a.oauthErr = "access_denied"
		}
		if a.oauthErr != "" {
			redirectTo = redirectBack(a.redirect, body.State, url.Values{"error": {a.oauthErr}})
			return nil
		}
		if err := db_helpers.SaveOAuthGrant(user.ID, a.app.ID, a.scope, tx); err != nil {
			return err
		}
		code, hash, err := db_helpers.NewOAuthSecret("hauz_ac_")
		if err != nil {
			return err
		}
		if err := db_helpers.CreateOAuthCode(&tables.OAuthCode{
			Hash: hash, FamilyID: extra.NextSnowflake(), UserID: user.ID, AppID: a.app.ID,
			RedirectURI: body.RedirectURI, Scope: a.scope, CodeChallenge: body.CodeChallenge,
			ExpiresAt: time.Now().Add(db_helpers.OAuthCodeTTL),
		}, tx); err != nil {
			return err
		}
		redirectTo = redirectBack(a.redirect, body.State, url.Values{"code": {code}})
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"redirect_to": redirectTo})
}
