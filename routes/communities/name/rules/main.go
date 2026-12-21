package communities_name_rules_routes_group

import "github.com/gin-gonic/gin"

func RulesR(r *gin.RouterGroup) {
	g := r.Group("/rules")
	g.GET("", getRules)
	g.PUT("", putRules)
	g.POST("/accept", acceptRules)
}
