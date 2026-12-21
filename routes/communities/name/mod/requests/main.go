package communities_name_mod_requests_routes_group

import (
	"github.com/gin-gonic/gin"

	requests_username "hauz.dev/api/routes/communities/name/mod/requests/username"
)

func RequestsR(r *gin.RouterGroup) {
	g := r.Group("/requests")
	g.GET("", listJoinRequests)
	requests_username.RequestsUsernameR(g)
}
