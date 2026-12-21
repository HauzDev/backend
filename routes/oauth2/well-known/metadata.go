package oauth2_well_known_routes_group

import (
	"net/http"

	oauth2common "hauz.dev/api/routes/oauth2/common"

	"github.com/gin-gonic/gin"
	db_helpers "hauz.dev/api/db/helpers"
)

func metadata(c *gin.Context) {
	api := oauth2common.Issuer() + "/api/v1/oauth2"
	c.JSON(http.StatusOK, gin.H{
		"issuer": oauth2common.Issuer(),
		// Página do site que mostra o consentimento e chama GET/POST /api/v1/oauth2/authorize.
		"authorization_endpoint":                         oauth2common.EnvOr("OAUTH2_AUTHORIZE_URL", oauth2common.Issuer()+"/oauth2/authorize"),
		"token_endpoint":                                 api + "/token",
		"revocation_endpoint":                            api + "/revoke",
		"userinfo_endpoint":                              api + "/userinfo",
		"scopes_supported":                               db_helpers.OAuthScopes,
		"response_types_supported":                       []string{"code"},
		"response_modes_supported":                       []string{"query"},
		"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":               []string{"S256"},
		"token_endpoint_auth_methods_supported":          []string{"client_secret_basic", "client_secret_post", "none"},
		"revocation_endpoint_auth_methods_supported":     []string{"client_secret_basic", "client_secret_post", "none"},
		"authorization_response_iss_parameter_supported": true,
	})
}
