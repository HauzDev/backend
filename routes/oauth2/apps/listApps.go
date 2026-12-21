package oauth2_apps_routes_group

import (
	"net/http"

	oauth2common "hauz.dev/api/routes/oauth2/common"

	"github.com/gin-gonic/gin"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// GET /v1/oauth2/apps
func listApps(c *gin.Context) {
	tx := db.GetReadDB()
	user, err := shared.AuthUser(c, tx)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	apps, err := db_helpers.ListOwnOAuthApps(user.ID, tx)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	out := make([]oauth2common.AppView, 0, len(apps))
	for _, app := range apps {
		out = append(out, oauth2common.View(app))
	}
	c.JSON(http.StatusOK, out)
}
