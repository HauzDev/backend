package communities_name_mod_post_routes_group

import (
	"github.com/gin-gonic/gin"

	post_id "hauz.dev/api/routes/communities/name/mod/post/id"
)

func GetCommunitiesNameModPostR(r *gin.RouterGroup) {
	post_id.PostIDR(r.Group("/post"))
}
