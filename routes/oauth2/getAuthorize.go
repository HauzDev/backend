package oauth2_routes_group

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /v1/oauth2/authorize
// Dados para a tela de consentimento. Se o pedido for inválido mas o app e a redirect_uri forem
// bons, devolve {"redirect_to"} para o site levar o navegador de volta ao app com o erro.
func getAuthorize(c *gin.Context) {
	var p authorizeParams
	if err := c.ShouldBindQuery(&p); err != nil || repeated(c.Request.URL.Query()) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	tx := db.GetReadDB()
	user, err := shared.AuthUser(c, tx)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	a, err := p.check(tx)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	if a.oauthErr != "" {
		c.JSON(http.StatusOK, gin.H{"redirect_to": redirectBack(a.redirect, p.State, url.Values{"error": {a.oauthErr}})})
		return
	}
	grant, err := db_helpers.GetOAuthGrantRow(user.ID, a.app.ID, tx)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"app":          publicApp(a.app),
		"scopes":       strings.Fields(a.scope),
		"redirect_uri": a.redirect,
		"granted":      strings.Fields(grant.Scope),
	})
}
