package organizations_id_roles_routes_group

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

// POST /organizations/:id/roles
func createRole(c *gin.Context) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return
	}
	var req organizations_roles_common.RoleRequest
	if c.ShouldBindJSON(&req) != nil || strings.TrimSpace(req.Name) == "" || len(req.Name) > 50 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	pos := uint8(128)
	if req.Position != nil {
		pos = *req.Position
	}
	if pos == 0 || pos == 255 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	perms := uint64(0)
	if req.Permissions != nil {
		perms = *req.Permissions
	}

	var role tables.OrganizationRole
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

		callerRoles, err := db_helpers.GetOrganizationUserRoles(user, org, tx)
		if err != nil {
			return err
		}
		var allowed uint64
		highest := uint8(255)
		for _, r := range callerRoles {
			highest = min(highest, r.Position)
			allowed |= r.Permissions
		}
		// Admin concentra todas as permissões.
		if db_helpers.HasPermissionOrganization(allowed, db_enums.OrganizationRolePermAdmin) {
			allowed = ^uint64(0)
		}
		// Posição menor = mais importante: o cargo novo precisa ficar abaixo de quem cria.
		if pos <= highest || perms&^allowed != 0 {
			return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
		}

		role = tables.OrganizationRole{OrganizationID: org.ID, Name: strings.TrimSpace(req.Name), Position: pos, Permissions: perms, Color: req.Color}
		if err := db_helpers.CreateOrganizationRole(&role, tx); err != nil {
			return shared.Err(http.StatusConflict, api_errors.MissingArgs)
		}
		return db_helpers.OrganizationAudit(tx, org.ID, user.ID, db_enums.OrganizationAuditRoleCreated, tables.AuditDetails{RoleID: &role.ID, Name: &role.Name, Position: &role.Position, Permissions: &role.Permissions, Color: role.Color})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, role)
}
