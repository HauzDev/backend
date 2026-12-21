package user_profile_affiliation

import "github.com/gin-gonic/gin"

func AffiliationR(r *gin.RouterGroup) {
	g := r.Group("/affiliation")
	g.GET("", getAffiliation)
	g.POST("", createAffiliation)
	g.PATCH("", changeAffiliation)
	g.DELETE("", removeAffiliation)
	g.GET("/options", listAffiliationOptions)
}
