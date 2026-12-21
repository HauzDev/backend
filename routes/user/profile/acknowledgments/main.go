package user_profile_acknowledgments

import (
	"github.com/gin-gonic/gin"

	user_profile_acknowledgments_id "hauz.dev/api/routes/user/profile/acknowledgments/id"
)

func AcknowledgmentsR(profileRG *gin.RouterGroup) {
	g := profileRG.Group("/acknowledgments")
	g.GET("", listOwnAcknowledgments)
	user_profile_acknowledgments_id.AcknowledgmentsIDR(g)
}
