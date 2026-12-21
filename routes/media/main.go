// Package media_routes_group: envio dos arquivos de postagem e entrega dos arquivos.
package media_routes_group

import (
	"github.com/gin-gonic/gin"

	media_key "hauz.dev/api/routes/media/key"
)

// MediaR registra o envio em /v1.
func MediaR(r *gin.RouterGroup) {
	g := r.Group("/media")
	g.POST("", uploadMedia)
	g.POST("/video", uploadVideo)
	g.POST("/file", uploadFile)
}

// FilesR registra a entrega dos arquivos, fora de /v1 (/api/media/:key/:file): uma tela pede dezenas de
// imagens, e elas não podem gastar o limite de requisições da API.
func FilesR(r *gin.Engine, limit gin.HandlerFunc) {
	media_key.KeyR(r.Group("/api").Group("/media", limit))
}
