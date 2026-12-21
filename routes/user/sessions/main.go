package user_sessions

import "github.com/gin-gonic/gin"

func Register(r *gin.RouterGroup) {
	g := r.Group("/sessions")
	g.GET("", list)
	g.DELETE("", deleteOthers)
	g.DELETE("/:id", deleteOne)
}
