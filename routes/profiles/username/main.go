package profiles_username_route_group

import (
	"github.com/gin-gonic/gin"
	acknowledgments "hauz.dev/api/routes/profiles/username/acknowledgments"
	follow_requests "hauz.dev/api/routes/profiles/username/follow-requests"
	following "hauz.dev/api/routes/profiles/username/following"
)

func ProfilesUsernameR(r *gin.RouterGroup) {
	var profileUsernameRG = r.Group("/:username")
	profileUsernameRG.GET("", getByUsername)
	profileUsernameRG.POST("/follow", followProfile)
	profileUsernameRG.DELETE("/follow", unfollowProfile)
	follow_requests.FollowRequestsR(profileUsernameRG)
	following.FollowingR(profileUsernameRG)
	profileUsernameRG.GET("/followers", listFollowers)
	profileUsernameRG.GET("/follows", listFollows)
	profileUsernameRG.GET("/affiliates", listAffiliates)
	profileUsernameRG.POST("/best-friend", setBestFriend)
	profileUsernameRG.DELETE("/best-friend", unsetBestFriend)

	acknowledgments.AcknowledgmentsR(profileUsernameRG)

	profileUsernameRG.GET("/posts", listProfilePosts)

	profileUsernameRG.GET("/xp", getProfileXP)
	profileUsernameRG.GET("/achievements", listAchievements)

	profileUsernameRG.POST("/block", blockProfile)
	profileUsernameRG.DELETE("/block", unblockProfile)
	profileUsernameRG.POST("/report", reportProfile)
}
