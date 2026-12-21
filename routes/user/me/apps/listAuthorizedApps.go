package user_me_apps

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// GET /v1/user/me/apps: apps OAuth2 que a conta autorizou.
func listAuthorizedApps(c *gin.Context) {
	tx := db.GetReadDB()
	user, err := shared.AuthUser(c, tx)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	grants, err := db_helpers.ListUserOAuthGrants(user.ID, tx)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	out := make([]gin.H, 0, len(grants))
	for _, g := range grants {
		out = append(out, gin.H{
			"client_id": strconv.FormatUint(g.AppID, 10), "username": g.App.Username, "name": g.App.Name,
			"website": g.App.Website, "scope": g.Scope, "created_at": g.CreatedAt, "updated_at": g.UpdatedAt,
		})
	}
	c.JSON(http.StatusOK, out)
}
