package organizations_id_roles_role_id_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// roleAccessTarget exige gerenciar cargos e que o cargo esteja abaixo do mais alto de quem pede.
func roleAccessTarget(c *gin.Context, tx *gorm.DB) (*tables.User, uint64, uint64, error) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return nil, 0, 0, nil
	}
	roleID, ok := shared.ParamID(c, "role_id", api_errors.MissingArgs)
	if !ok {
		return nil, 0, 0, nil
	}
	user, err := shared.AuthUser(c, tx)
	if err != nil {
		return nil, 0, 0, err
	}
	org, err := db_helpers.GetOrganizationByID(orgID, tx)
	if err != nil {
		return nil, 0, 0, err
	}
	if org == nil {
		return nil, 0, 0, shared.Err(http.StatusNotFound, api_errors.InvalidOrganization)
	}
	member, err := db_helpers.GetOrganizationMemberByUserAndOrganization(user, org, tx)
	if err != nil {
		return nil, 0, 0, err
	}
	if member == nil || member.Status != "accepted" {
		return nil, 0, 0, shared.Err(http.StatusForbidden, api_errors.InvalidOrganization)
	}
	if !db_helpers.UserHaveOrganizationPerm(user, org, db_enums.OrganizationRolePermManageRoles, tx) {
		return nil, 0, 0, shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
	}
	roleP, err := db_helpers.GetOrganizationRoleRow(roleID, org.ID, tx)
	if err != nil {
		return nil, 0, 0, err
	}
	role := *roleP
	if role.ID == 0 || role.Position == 0 || role.Position == 255 {
		return nil, 0, 0, shared.Err(http.StatusNotFound, api_errors.MissingArgs)
	}
	roles, err := db_helpers.GetOrganizationUserRoles(user, org, tx)
	if err != nil {
		return nil, 0, 0, err
	}
	highest := uint8(255)
	for _, r := range roles {
		highest = min(highest, r.Position)
	}
	if role.Position <= highest {
		return nil, 0, 0, shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
	}
	return user, org.ID, role.ID, nil
}
