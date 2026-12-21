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

// POST /organizations/:id/organizations/:username
// Convida a organização username para ser membro (permissão Gerenciar membros).
func inviteOrganization(c *gin.Context) {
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
		if other.ID == org.ID {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		current, err := db_helpers.GetOrgMembership(org.ID, other.ID, tx)
		if err != nil {
			return err
		}
		if current != nil {
			return shared.Err(http.StatusConflict, organizations_id_common.OrgMembershipExists)
		}
		if err := db_helpers.CreateOrgMembershipInvite(org.ID, other.ID, tx); err != nil {
			return err
		}
		return db_helpers.OrganizationAudit(tx, org.ID, user.ID, db_enums.OrganizationAuditMemberInvited, tables.AuditDetails{TargetOrganizationID: &other.ID})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusCreated)
}
