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

type updateRoleBody struct {
	extra.OptionalOrg
	Name        string                  `json:"name"`
	Position    *uint8                  `json:"position"`
	Permissions *db_enums.CommunityPerm `json:"permissions"`
	Color       *uint32                 `json:"color"`
	Hoist       *bool                   `json:"hoist"`
}

// PATCH /communities/:name/roles/:id
// Nos cargos reservados (membro e convidado) o nome e a posição não mudam. No do dono, só o próprio
// dono altera, e apenas a cor e a exibição separada.
func updateRole(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var body updateRoleBody
	if c.ShouldBindJSON(&body) != nil || !extra.ValidateCommunityName(name) ||
		(body.Name != "" && strings.TrimSpace(body.Name) == "") ||
		utf8.RuneCountInString(body.Name) > maxRoleName ||
		(body.Position != nil && (*body.Position == db_enums.CommunityRoleOwner || *body.Position == db_enums.CommunityRoleMember || *body.Position == db_enums.CommunityRoleGuest)) ||
		(body.Name == "" && body.Position == nil && body.Permissions == nil && body.Color == nil && body.Hoist == nil) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	roleID, ok := shared.ParamID(c, "id", api_errors.MissingArgs)
	if !ok {
		return
	}

	var role *tables.CommunityRole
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

		role, err = db_helpers.GetCommunityRoleByID(roleID, community, tx)
		if err != nil {
			return err
		}
		if role == nil {
			return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
		}
		owner := role.Position == db_enums.CommunityRoleOwner
		if owner {
			if actorPosition != db_enums.CommunityRoleOwner {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
			if body.Name != "" || body.Position != nil || body.Permissions != nil {
				return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
			}
		} else if actorPosition >= role.Position {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		// Cargo protegido de app: só o próprio app o tem, e só some quando ele sai.
		if role.AppID != nil {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		reserved := role.Position == db_enums.CommunityRoleMember || role.Position == db_enums.CommunityRoleGuest
		if reserved && (body.Name != "" || body.Position != nil || (body.Permissions == nil && body.Color == nil && body.Hoist == nil)) {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}

		updates := map[string]interface{}{}
		if body.Name != "" {
			updates["name"] = strings.TrimSpace(body.Name)
		}
		if body.Position != nil {
			if actorPosition >= *body.Position {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
			samePosition, err := db_helpers.CountCommunityRolesAtPosition(community.ID, *body.Position, role.ID, tx)
			if err != nil {
				return err
			}
			if samePosition > 0 {
				return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
			}
			updates["position"] = *body.Position
		}
		if body.Permissions != nil {
			if reserved && *body.Permissions&db_enums.CommunityModerationPerms != 0 {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
			if *body.Permissions&^actorPerms != 0 {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
			updates["permissions"] = *body.Permissions
		}
		if body.Color != nil {
			updates["color"] = *body.Color
		}
		if body.Hoist != nil {
			updates["hoist"] = *body.Hoist
		}

		before := *role
		if err := db_helpers.UpdateCommunityRole(role, community.ID, updates, tx); err != nil {
			return err
		}
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, db_enums.CommunityAuditRoleUpdated, tables.AuditDetails{
			RoleID: &role.ID, Name: &role.Name, OldName: &before.Name, Position: &role.Position, OldPosition: &before.Position,
			Permissions: (*uint64)(&role.Permissions), OldPermissions: (*uint64)(&before.Permissions), Color: role.Color, OldColor: before.Color,
		})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, role)
}
