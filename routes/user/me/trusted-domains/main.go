package user_me_trusted_domains

import "github.com/gin-gonic/gin"

func TrustedDomainsR(me *gin.RouterGroup) {
	g := me.Group("/trusted-domains")
	g.GET("", listTrustedDomains)
	g.POST("", addTrustedDomain)
	g.DELETE("/:domain", removeTrustedDomain)
}
