package organizations_id_memberships_routes_group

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

// POST /organizations/:id/memberships/:username
// A organização :id aceita o convite da organização username (permissão Gerenciar membros em :id).
func acceptMembership(c *gin.Context) {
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
		affected, err := db_helpers.AcceptOrgMembershipInvite(other.ID, org.ID, tx)
		if err != nil {
			return err
		}
		if affected == 0 {
			return shared.Err(http.StatusNotFound, organizations_id_common.OrgMembershipMissing)
		}
		if err := db_helpers.OrganizationAudit(tx, other.ID, user.ID, db_enums.OrganizationAuditMemberJoined, tables.AuditDetails{TargetOrganizationID: &org.ID}); err != nil {
			return err
		}
		return db_helpers.OrganizationAudit(tx, org.ID, user.ID, db_enums.OrganizationAuditMemberJoined, tables.AuditDetails{TargetOrganizationID: &other.ID})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
