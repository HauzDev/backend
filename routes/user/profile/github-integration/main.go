package user_profile_github_integration

import "github.com/gin-gonic/gin"

func GithubIntegrationR(r *gin.RouterGroup) {
	g := r.Group("/github-integration")
	g.GET("", listGithubIntegrations)
	g.POST("", createGithubIntegration)
	g.DELETE("/:id", deleteGithubIntegration)
	g.POST("/:id", githubWebhook)
}
