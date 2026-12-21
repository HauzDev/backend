package communities_name_routes_group

import (
	"github.com/gin-gonic/gin"
	communities_name_rules_routes_group "hauz.dev/api/routes/communities/name/rules"

	communities_name_apps_routes_group "hauz.dev/api/routes/communities/name/apps"
	communities_name_channels_routes_group "hauz.dev/api/routes/communities/name/channels"
	communities_name_members_routes_group "hauz.dev/api/routes/communities/name/members"
	communities_name_mod_routes_group "hauz.dev/api/routes/communities/name/mod"
	communities_name_roles_routes_group "hauz.dev/api/routes/communities/name/roles"
)

func GetCommunitiesNameR(r *gin.RouterGroup) {
	var communitiesRG = r.Group("/:name")
	communitiesRG.POST("", createCommunity)
	communitiesRG.GET("", getCommunity)
	communitiesRG.PATCH("", updateCommunity)
	communitiesRG.PUT("/avatar", putCommunityAvatar)
	communitiesRG.PUT("/banner", putCommunityBanner)
	communitiesRG.GET("/feed", getCommunityFeed)
	communitiesRG.DELETE("", deleteCommunity)
	communitiesRG.POST("/join", joinCommunity)
	communitiesRG.POST("/leave", leaveCommunity)
	communitiesRG.POST("/transfer", transferCommunity)
	communitiesRG.GET("/sidebar", getMemberSidebar)
	communitiesRG.GET("/ws", communitySocket)
	communitiesRG.POST("/seen", seenCommunity)
	communities_name_rules_routes_group.RulesR(communitiesRG)
	communitiesRG.GET("/audit-logs", listAuditLogs)
	communitiesRG.GET("/events", getCommunityEvents)
	communitiesRG.POST("/events", createCommunityEvent)
	communities_name_mod_routes_group.GetCommunitiesNameModR(communitiesRG)

	// /apps
	communities_name_apps_routes_group.GetCommunitiesNameAppsR(communitiesRG)
	// /channels
	communities_name_channels_routes_group.GetCommunitiesNameChannelsR(communitiesRG)
	// /members
	communities_name_members_routes_group.GetCommunitiesNameMembersR(communitiesRG)
	// /roles
	communities_name_roles_routes_group.GetCommunitiesNameRolesR(communitiesRG)
}
