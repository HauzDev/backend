package apps_routes_group

import (
	"github.com/gin-gonic/gin"

	apps_by_username "hauz.dev/api/routes/apps/by-username"
	apps_id "hauz.dev/api/routes/apps/id"
)

// AppsR registra as rotas de gestão de apps. Quem as usa é uma pessoa logada, nunca um app (ver restrictApps).
// Criar e listar os apps de uma organização fica em /organizations/:id/apps.
func AppsR(r *gin.RouterGroup) {
	g := r.Group("/apps")
	g.GET("/gateway", gateway)
	apps_by_username.ByUsernameR(g)
	apps_id.AppsIDR(g)
}
