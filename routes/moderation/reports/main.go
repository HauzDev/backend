package moderation_reports_routes_group

import (
	"github.com/gin-gonic/gin"
)

func ReportsR(r *gin.RouterGroup) {
	g := r.Group("/reports")
	g.GET("", listReports)
	g.GET("/:id", getReport)
	g.PATCH("/:id", handleReport)
}
