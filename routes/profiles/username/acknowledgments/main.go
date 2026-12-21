package profiles_username_acknowledgments_route_group

import (
	"github.com/gin-gonic/gin"

	acknowledgments_id "hauz.dev/api/routes/profiles/username/acknowledgments/id"
)

func AcknowledgmentsR(r *gin.RouterGroup) {
	g := r.Group("/acknowledgments")
	g.GET("", listAcknowledgments)
	g.POST("", createAcknowledgment)
	acknowledgments_id.AcknowledgmentsIDR(g)
}
