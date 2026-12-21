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
	"hauz.dev/api/routes/shared"
)

// DELETE /organizations/:id/members/id/:user_id
// Com o próprio ID, sai da organização ou recusa o convite; com o de outro, remove (o alvo precisa
// estar abaixo de quem remove).
func removeMember(c *gin.Context) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return
	}
	targetID, ok := shared.ParamID(c, "user_id", api_errors.MissingArgs)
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

		org, err := db_helpers.GetOrganizationByID(orgID, tx)
		if err != nil {
			return err
		}
		if org == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidOrganization)
		}
		if targetID == user.ID {
			return leave(tx, org, user)
		}
		member, err := db_helpers.GetOrganizationMemberByUserAndOrganization(user, org, tx)
		if err != nil {
			return err
		}
		if member == nil || member.Status != "accepted" {
			return shared.Err(http.StatusForbidden, api_errors.InvalidOrganization)
		}
		if !db_helpers.UserHaveOrganizationPerm(user, org, db_enums.OrganizationRolePermManageMembers, tx) {
			return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
		}

		target, err := db_helpers.GetOrganizationMemberByUserAndOrganization(&tables.User{TableID: tables.TableID{ID: targetID}}, org, tx)
		if err != nil {
			return err
		}
		if target != nil {
			targetRoles, err := db_helpers.GetOrganizationMemberRoles(target, tx)
			if err != nil {
				return err
			}
			callerRoles, err := db_helpers.GetOrganizationUserRoles(user, org, tx)
			if err != nil {
				return err
			}
			callerTop, targetTop := uint8(255), uint8(255)
			for _, r := range callerRoles {
				callerTop = min(callerTop, r.Position)
			}
			for _, r := range targetRoles {
				targetTop = min(targetTop, r.Position)
			}
			if targetTop <= callerTop && !member.Staff {
				return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
			}
		}

		affected, err := db_helpers.DeleteOrganizationMember(org.ID, targetID, tx)
		if err != nil {
			return err
		}
		if affected == 0 {
			return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
		}
		// Cancelar um convite pendente não avisa ninguém.
		if target != nil && target.Status == "accepted" {
			if err := notifyMembership(org, targetID, "removed", tx); err != nil {
				return err
			}
		}
		return db_helpers.OrganizationAudit(tx, org.ID, user.ID, db_enums.OrganizationAuditMemberRemoved, tables.AuditDetails{TargetUserID: &targetID})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
