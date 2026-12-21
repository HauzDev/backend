package communities_name_mod_routes_group

import (
	"github.com/gin-gonic/gin"

	post "hauz.dev/api/routes/communities/name/mod/post"
	reports "hauz.dev/api/routes/communities/name/mod/reports"
	requests "hauz.dev/api/routes/communities/name/mod/requests"
	users "hauz.dev/api/routes/communities/name/mod/user"
)

// GetCommunitiesNameModR monta /communities/:name/mod. O registro de auditoria fica em /communities/:name/audit-logs.
func GetCommunitiesNameModR(r *gin.RouterGroup) {
	mod := r.Group("/mod")
	mod.GET("/bans", listBans)
	post.GetCommunitiesNameModPostR(mod)
	users.GetCommunitiesNameModUserR(mod)
	requests.RequestsR(mod)
	reports.ReportsR(mod)
}
