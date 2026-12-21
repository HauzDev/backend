package user_profile_route_group

import (
	"github.com/gin-gonic/gin"
	user_profile_acknowledgments "hauz.dev/api/routes/user/profile/acknowledgments"
	user_profile_affiliation "hauz.dev/api/routes/user/profile/affiliation"
	user_profile_github_integration "hauz.dev/api/routes/user/profile/github-integration"
	user_profile_history "hauz.dev/api/routes/user/profile/history"
	user_profile_username "hauz.dev/api/routes/user/profile/username"
)

func ProfileR(r *gin.RouterGroup) {
	var profileRG = r.Group("/profile")
	profileRG.GET("", getProfile)
	profileRG.POST("", createProfile)
	profileRG.PATCH("", modifyProfile)
	profileRG.PUT("/avatar", putAvatar)
	profileRG.PUT("/banner", putBanner)
	profileRG.PATCH("/settings", patchSettings)
	profileRG.PATCH("/privacy", patchPrivacy)
	profileRG.GET("/verification", getVerification)
	profileRG.POST("/verification", requestVerification)
	profileRG.GET("/xp", getOwnXP)
	profileRG.GET("/blocks", listBlocks)

	user_profile_username.UsernameR(profileRG)
	user_profile_acknowledgments.AcknowledgmentsR(profileRG)
	user_profile_affiliation.AffiliationR(profileRG)
	user_profile_github_integration.GithubIntegrationR(profileRG)
	user_profile_history.HistoryR(profileRG)
}
