package communities_name_mod_reports_routes_group

import "github.com/gin-gonic/gin"

func ReportsR(r *gin.RouterGroup) {
	g := r.Group("/reports")
	g.GET("", listCommunityReports)
	g.PATCH("/:id", handleCommunityReport)
}
