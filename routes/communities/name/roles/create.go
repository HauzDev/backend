package communities_name_roles_routes_group

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

type createRoleBody struct {
	extra.OptionalOrg
	Name        string                  `json:"name"`
	Position    *uint8                  `json:"position"`
	Permissions *db_enums.CommunityPerm `json:"permissions"`
	Color       *uint32                 `json:"color"`
	Hoist       bool                    `json:"hoist"`
}

// POST /communities/:name/roles
func createRole(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var body createRoleBody
	if c.ShouldBindJSON(&body) != nil || !extra.ValidateCommunityName(name) ||
		strings.TrimSpace(body.Name) == "" || utf8.RuneCountInString(body.Name) > maxRoleName || body.Position == nil || body.Permissions == nil ||
		*body.Position == db_enums.CommunityRoleOwner || *body.Position == db_enums.CommunityRoleMember || *body.Position == db_enums.CommunityRoleGuest {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var role tables.CommunityRole
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}

		community, err := db_helpers.GetCommunityByName(name, tx)
		if err != nil {
			return err
		}
		if community == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		roles, err := db_helpers.GetProfileCommunityRoles(actor.Profile, community, tx)
		if err != nil {
			return err
		}
		actorPerms := db_helpers.GetProfileCommunityPermsByRoles(roles)
		// Admin concede todas as permissões, inclusive ao criar ou editar cargos.
		if actorPerms&db_enums.CommunityPermAdmin != 0 {
			actorPerms = ^db_enums.CommunityPerm(0)
		}
		if !db_helpers.ProfileHasPermissionCommunity(actorPerms, db_enums.CommunityPermManageRoles) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		actorPosition := uint8(db_enums.CommunityRoleGuest)
		for _, r := range roles {
			if r.Position < actorPosition {
				actorPosition = r.Position
			}
		}

		if actorPosition >= *body.Position || *body.Permissions&^actorPerms != 0 {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		samePosition, err := db_helpers.CountCommunityRolesAtPosition(community.ID, *body.Position, 0, tx)
		if err != nil {
			return err
		}
		if samePosition > 0 {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}

		role = tables.CommunityRole{CommunityID: community.ID, Name: strings.TrimSpace(body.Name), Position: *body.Position, Permissions: *body.Permissions, Color: body.Color, Hoist: body.Hoist}
		if err := db_helpers.CreateCommunityRole(&role, tx); err != nil {
			return err
		}
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, db_enums.CommunityAuditRoleCreated, tables.AuditDetails{RoleID: &role.ID, Name: &role.Name, Position: &role.Position, Permissions: (*uint64)(&role.Permissions), Color: role.Color})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, role)
}
