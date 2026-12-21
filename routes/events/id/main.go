package events_id_routes_group

import "github.com/gin-gonic/gin"

func EventsIDR(r *gin.RouterGroup) {
	g := r.Group("/:id")
	g.PATCH("", patchEvent)
	g.POST("/attendees", attend)
	g.DELETE("/attendees", unattend)
	g.POST("/start", startEvent)
}
