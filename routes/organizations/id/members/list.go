package organizations_id_members_routes_group

import (
	"net/http"
	"sort"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

type memberResponse struct {
	UserID                uint64          `json:"user_id"`
	Profile               *tables.Profile `json:"profile"`
	Status                string          `json:"status"`
	Roles                 []memberRole    `json:"roles"`
	CommunitiesRestricted bool            `json:"communities_restricted"`
	CreatedAt             time.Time       `json:"created_at"`
}

type memberRole struct {
	ID          uint64  `json:"id"`
	Name        string  `json:"name"`
	Position    uint8   `json:"position"`
	Permissions uint64  `json:"permissions"`
	Color       *uint32 `json:"color"`
}

// GET /organizations/:id/members ?page=0&limit=20 (só membros)
func listMembers(c *gin.Context) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return
	}

	page, limit := shared.Page(c)
	var members []tables.OrganizationMember
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}

		org, err := db_helpers.GetOrganizationByID(orgID, tx)
		if err != nil {
			return err
		}
		if org == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidOrganization)
		}
		member, err := db_helpers.GetOrganizationMemberByUserAndOrganization(user, org, tx)
		if err != nil {
			return err
		}
		if member == nil || member.Status != "accepted" {
			return shared.Err(http.StatusForbidden, api_errors.InvalidOrganization)
		}

		members, err = db_helpers.ListAcceptedOrganizationMembers(org.ID, page, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	// Só o perfil: os dados da conta (e-mail, ...) nunca saem daqui. user_id é usado nas rotas de membros.
	out := make([]memberResponse, 0, len(members))
	for _, m := range members {
		roles := make([]memberRole, 0, len(m.Roles))
		for _, r := range m.Roles {
			roles = append(roles, memberRole{ID: r.OrganizationRoleID, Name: r.OrganizationRole.Name, Position: r.OrganizationRole.Position, Permissions: r.OrganizationRole.Permissions, Color: r.OrganizationRole.Color})
		}
		sort.Slice(roles, func(i, j int) bool { return roles[i].Position < roles[j].Position })
		out = append(out, memberResponse{UserID: m.UserID, Profile: m.User.Profile, Status: m.Status, Roles: roles, CommunitiesRestricted: m.CommunitiesRestricted, CreatedAt: m.CreatedAt})
	}
	c.JSON(http.StatusOK, out)
}
