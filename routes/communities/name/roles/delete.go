package communities_name_roles_routes_group

import (
	"net/http"
	"strings"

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

// DELETE /communities/:name/roles/:id
func deleteRole(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var query extra.OptionalOrg
	if c.ShouldBindQuery(&query) != nil || !extra.ValidateCommunityName(name) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	roleID, ok := shared.ParamID(c, "id", api_errors.MissingArgs)
	if !ok {
		return
	}

	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, query.OrganizationID, db_enums.OrganizationRolePerm(0), tx)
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

		role, err := db_helpers.GetCommunityRoleByID(roleID, community, tx)
		if err != nil {
			return err
		}
		if role == nil || role.Position == db_enums.CommunityRoleOwner ||
			role.Position == db_enums.CommunityRoleMember || role.Position == db_enums.CommunityRoleGuest {
			return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
		}
		// Cargo protegido de app: só o próprio app o tem, e só some quando ele sai.
		if role.AppID != nil {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		if actorPosition >= role.Position {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}

		if err := db_helpers.DeleteCommunityRole(role.ID, community.ID, tx); err != nil {
			return err
		}
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, db_enums.CommunityAuditRoleDeleted, tables.AuditDetails{RoleID: &role.ID, Name: &role.Name})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
