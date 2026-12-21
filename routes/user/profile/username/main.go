package user_profile_username

import "github.com/gin-gonic/gin"

func UsernameR(r *gin.RouterGroup) {
	g := r.Group("/username")
	g.PATCH("", patchUsername)
	g.GET("/:username", usernameAvailability)
}
