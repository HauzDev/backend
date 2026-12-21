// Package moderation_routes_group reúne as rotas dos moderadores da plataforma (/moderation).
// O que as subpastas compartilham fica em guard/.
package moderation_routes_group

import (
	"github.com/gin-gonic/gin"

	moderation_apps "hauz.dev/api/routes/moderation/apps"
	moderation_beta_flags "hauz.dev/api/routes/moderation/beta-flags"
	moderation_communities "hauz.dev/api/routes/moderation/communities"
	moderation_organization_requests "hauz.dev/api/routes/moderation/organization-requests"
	moderation_organizations "hauz.dev/api/routes/moderation/organizations"
	moderation_posts "hauz.dev/api/routes/moderation/posts"
	moderation_profiles "hauz.dev/api/routes/moderation/profiles"
	moderation_punishments "hauz.dev/api/routes/moderation/punishments"
	moderation_reports "hauz.dev/api/routes/moderation/reports"
	moderation_users "hauz.dev/api/routes/moderation/users"
	moderation_verification_requests "hauz.dev/api/routes/moderation/verification-requests"
)

func ModerationR(r *gin.RouterGroup) {
	g := r.Group("/moderation")
	g.POST("/invites", createInvitesForAll)
	g.GET("/stats", stats)
	g.POST("/reputation", recalculateReputation)
	g.GET("/staff", listStaff)
	g.GET("/audit-logs", listAuditLogs)
	moderation_reports.ReportsR(g)
	moderation_posts.PostsR(g)
	moderation_users.GetModerationUsersR(g)
	moderation_punishments.GetModerationPunishmentsR(g)
	moderation_communities.CommunitiesR(g)
	moderation_organizations.OrganizationsR(g)
	moderation_organization_requests.OrganizationRequestsR(g)
	moderation_verification_requests.VerificationRequestsR(g)
	moderation_profiles.ProfilesR(g)
	moderation_apps.AppsR(g)
	moderation_beta_flags.BetaFlagsR(g)
}
