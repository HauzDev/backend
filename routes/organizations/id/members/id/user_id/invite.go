package organizations_id_members_id_user_id_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	organizations_members_common "hauz.dev/api/routes/organizations/id/members/common"
	"hauz.dev/api/routes/shared"
)

// POST /organizations/:id/members/id/:user_id
// Com o próprio ID, aceita um convite pendente; com o de outro usuário, convida (exige gerenciar membros).
func invite(c *gin.Context) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return
	}
	targetID, ok := shared.ParamID(c, "user_id", api_errors.MissingArgs)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, org, err := organizations_members_common.InviteContext(c, orgID, targetID, tx)
		if err != nil {
			return err
		}
		if targetID != user.ID {
			return organizations_members_common.InviteMember(user, org, targetID, tx)
		}
		// Com o próprio ID, aceita o convite pendente.
		if err := db_helpers.CheckOrganizationLimit(user.ID, tx); err != nil {
			return err
		}
		defaultRole, err := db_helpers.GetOrganizationRoleByPosition(org.ID, db_enums.OrganizationRoleMember, tx)
		if err != nil {
			return err
		}
		affected, err := db_helpers.AcceptOrganizationInvite(org.ID, user.ID, tx)
		if err != nil {
			return err
		}
		if affected != 1 {
			return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
		}
		if err := db_helpers.AssignOrganizationRole(org.ID, user.ID, defaultRole.ID, tx); err != nil {
			return err
		}
		joined, err := db_helpers.GetUserByID(user.ID, tx)
		if err != nil {
			return err
		}
		if joined != nil && joined.ProfileID != nil {
			db_helpers.TryNotify(org.ProfileID, db_enums.NotificationOrganizationMember, joined.ProfileID, nil, tables.NotificationDetails{OrganizationID: &org.ID}, tx)
		}
		return db_helpers.OrganizationAudit(tx, org.ID, user.ID, db_enums.OrganizationAuditMemberJoined, tables.AuditDetails{TargetUserID: &user.ID})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
