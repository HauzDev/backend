package organizations_id_roles_role_id_routes_group

import (
	"net/http"
	"strings"

	organizations_roles_common "hauz.dev/api/routes/organizations/id/roles/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// PATCH /organizations/:id/roles/:role_id
func patchRole(c *gin.Context) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return
	}
	roleID, ok := shared.ParamID(c, "role_id", api_errors.MissingArgs)
	if !ok {
		return
	}
	var req organizations_roles_common.RoleRequest
	if c.ShouldBindJSON(&req) != nil || len(req.Name) > 50 || (req.Name != "" && strings.TrimSpace(req.Name) == "") ||
		(req.Name == "" && req.Position == nil && req.Permissions == nil && req.Color == nil) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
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
		if !db_helpers.UserHaveOrganizationPerm(user, org, db_enums.OrganizationRolePermManageRoles, tx) {
			return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
		}

		roleP, err := db_helpers.GetOrganizationRoleRow(roleID, org.ID, tx)
		if err != nil {
			return err
		}
		role := *roleP
		if role.ID == 0 {
			return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
		}
		callerRoles, err := db_helpers.GetOrganizationUserRoles(user, org, tx)
		if err != nil {
			return err
		}
		highest := uint8(255)
		var own uint64
		for _, r := range callerRoles {
			highest = min(highest, r.Position)
			own |= r.Permissions
		}

		// Admin concentra todas as permissões.
		if db_helpers.HasPermissionOrganization(own, db_enums.OrganizationRolePermAdmin) {
			own = ^uint64(0)
		}
		// Posição menor = mais importante: só dá para editar cargos abaixo do seu.
		// No cargo do dono (0), só o próprio dono altera, e apenas a cor.
		if role.Position == db_enums.OrganizationRoleOwner {
			if highest != db_enums.OrganizationRoleOwner {
				return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
			}
			if req.Name != "" || req.Position != nil || req.Permissions != nil {
				return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
			}
		} else if role.Position <= highest {
			return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
		}

		// O cargo padrão de membro (255) só aceita mudar permissões e cor.
		if role.Position == db_enums.OrganizationRoleMember && (req.Name != "" || req.Position != nil) {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}

		updates := map[string]any{}
		if req.Color != nil {
			updates["color"] = *req.Color
		}
		if req.Name != "" {
			updates["name"] = strings.TrimSpace(req.Name)
		}
		if req.Position != nil {
			if *req.Position <= highest || *req.Position == 255 || *req.Position == 0 {
				return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
			}
			updates["position"] = *req.Position
		}
		if req.Permissions != nil {
			if role.Position == db_enums.OrganizationRoleMember &&
				*req.Permissions&uint64(db_enums.OrganizationModerationPerms) != 0 {
				return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
			}
			if *req.Permissions&^own != 0 {
				return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
			}
			updates["permissions"] = *req.Permissions
		}
		before := role
		updateErr, err := db_helpers.UpdateOrganizationRole(&role, updates, tx)
		if updateErr != nil {
			return shared.Err(http.StatusConflict, api_errors.MissingArgs)
		}
		if err != nil {
			return err
		}
		return db_helpers.OrganizationAudit(tx, org.ID, user.ID, db_enums.OrganizationAuditRoleUpdated, tables.AuditDetails{
			RoleID: &role.ID, Name: &role.Name, OldName: &before.Name, Position: &role.Position, OldPosition: &before.Position,
			Permissions: &role.Permissions, OldPermissions: &before.Permissions, Color: role.Color, OldColor: before.Color,
		})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
