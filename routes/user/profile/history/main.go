package user_profile_history

import "github.com/gin-gonic/gin"

func HistoryR(r *gin.RouterGroup) {
	g := r.Group("/history")
	g.GET("", listHistory)
	g.DELETE("", clearHistory)
	g.DELETE("/:post_id", deleteHistoryItem)
}
