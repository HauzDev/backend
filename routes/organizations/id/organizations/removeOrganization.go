package organizations_id_organizations_routes_group

import (
	"net/http"

	organizations_id_common "hauz.dev/api/routes/organizations/id/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// DELETE /organizations/:id/organizations/:username
// Remove a organização membro ou cancela o convite (permissão Gerenciar membros).
func removeOrganization(c *gin.Context) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return
	}

	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, org, err := organizations_id_common.OrganizationActor(c, orgID, db_enums.OrganizationRolePermManageMembers, tx)
		if err != nil {
			return err
		}
		other, err := organizations_id_common.OrganizationByUsername(c.Param("username"), tx)
		if err != nil {
			return err
		}
		affected, err := db_helpers.DeleteOrgMembership(org.ID, other.ID, tx)
		if err != nil {
			return err
		}
		if affected == 0 {
			return shared.Err(http.StatusNotFound, organizations_id_common.OrgMembershipMissing)
		}
		return db_helpers.OrganizationAudit(tx, org.ID, user.ID, db_enums.OrganizationAuditMemberRemoved, tables.AuditDetails{TargetOrganizationID: &other.ID})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
