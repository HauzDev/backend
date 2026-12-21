package routes

import (
	"github.com/gin-gonic/gin"
	captcha_routes_group "hauz.dev/api/routes/captcha"
	media_routes_group "hauz.dev/api/routes/media"
	telemetry_routes_group "hauz.dev/api/routes/telemetry"
	webhooks_routes_group "hauz.dev/api/routes/webhooks"

	"hauz.dev/api/extra/ratelimit"
	apps_routes_group "hauz.dev/api/routes/apps"
	communities_routes_group "hauz.dev/api/routes/communities"
	events_routes_group "hauz.dev/api/routes/events"
	moderation_routes_group "hauz.dev/api/routes/moderation"
	oauth2_routes_group "hauz.dev/api/routes/oauth2"
	organizations_routes_group "hauz.dev/api/routes/organizations"
	post_routes_group "hauz.dev/api/routes/posts"
	profiles_routes_group "hauz.dev/api/routes/profiles"
	search_routes_group "hauz.dev/api/routes/search"
	user_routes_group "hauz.dev/api/routes/user"
)

func RegisterRoutes(r *gin.Engine) {
	// Cache-Control padrão. Primeiro de todos, para valer também no 404 e no preflight.
	r.Use(noStore)
	// CORS das rotas OAuth2 sem cookie. Precisa vir antes de todas as rotas.
	r.Use(oauth2_routes_group.CORS)
	// Escritas vindas de outra origem (csrf.go).
	r.Use(checkOrigin)

	var api_group = r.Group("/api")

	var v1_group = api_group.Group("/v1")

	// Ratelimit em todas as rotas de /v1 (tabela em ratelimits.go). Precisa vir antes das rotas.
	v1_group.Use(ratelimit.Middleware(rateLimits))
	// Apps (token "App ...") não usam certas rotas (restrictApps.go).
	v1_group.Use(restrictApps)
	// Membros de organização restritos a certas comunidades (também precisa vir antes das rotas).
	v1_group.Use(restrictOrgCommunities)
	// Sinais de interesse (telemetry.go), também antes das rotas.
	v1_group.Use(telemetry)

	// Rotas Independentes
	v1_group.GET("/feed", getFeed)
	captcha_routes_group.CaptchaR(v1_group)
	webhooks_routes_group.WebhooksR(v1_group)
	telemetry_routes_group.TelemetryR(v1_group)
	communities_routes_group.GetCommunitiesR(v1_group)
	user_routes_group.UserR(v1_group)
	post_routes_group.PostsR(v1_group)
	profiles_routes_group.ProfilesR(v1_group)
	organizations_routes_group.GetOrganizationsR(v1_group)
	apps_routes_group.AppsR(v1_group)
	search_routes_group.SearchR(v1_group)
	events_routes_group.EventsR(v1_group)
	moderation_routes_group.ModerationR(v1_group)
	media_routes_group.MediaR(v1_group)
	media_routes_group.FilesR(r, ratelimit.Middleware(rateLimits))
	oauth2_routes_group.Register(v1_group)
	// Fora de /v1, então recebe o ratelimit à parte.
	oauth2_routes_group.RegisterWellKnown(r, ratelimit.Middleware(rateLimits))

	ratelimit.Audit(rateLimits, r.Routes())
}
