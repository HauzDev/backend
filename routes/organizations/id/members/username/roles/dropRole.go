package organizations_id_members_username_roles_routes_group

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

// DELETE /organizations/:id/members/:username/roles/:role_id
func dropRole(c *gin.Context) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return
	}
	roleID, ok := shared.ParamID(c, "role_id", api_errors.MissingArgs)
	if !ok {
		return
	}
	username := c.Param("username")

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

		targetProfile, err := db_helpers.GetProfileByUsername(username, tx)
		if err != nil {
			return err
		}
		if targetProfile == nil {
			return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
		}
		target, err := db_helpers.GetUserByProfile(*targetProfile, tx)
		if err != nil {
			return err
		}
		if target == nil {
			return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
		}
		targetMembers, err := db_helpers.CountAcceptedOrganizationMember(org.ID, target.ID, tx)
		if err != nil {
			return err
		}
		if targetMembers == 0 {
			return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
		}

		roleP, err := db_helpers.GetAssignableOrganizationRole(roleID, org.ID, tx)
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
		for _, r := range callerRoles {
			highest = min(highest, r.Position)
		}
		if role.Position <= highest {
			return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
		}
		// Como na remoção de membros: o alvo precisa estar abaixo de você (ou ser você).
		if target.ID != user.ID && !member.Staff {
			targetMember, err := db_helpers.GetOrganizationMemberByUserAndOrganization(target, org, tx)
			if err != nil {
				return err
			}
			targetRoles, err := db_helpers.GetOrganizationMemberRoles(targetMember, tx)
			if err != nil {
				return err
			}
			for _, r := range targetRoles {
				if r.Position <= highest {
					return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
				}
			}
		}

		// Membro com acesso restrito não remove cargo que carrega restrição (de si ou de outros).
		own, err := db_helpers.GetOrgAccess(org.ID, user.ID, tx)
		if err != nil {
			return err
		}
		if own.Restricted() && !db_helpers.IsStaffAdmin(user) {
			for _, kind := range []string{tables.OrgAccessTargetCommunity, tables.OrgAccessTargetChannel} {
				mode, _, err := db_helpers.OrgAccessList(org.ID, tables.OrgAccessSubjectRole, role.ID, kind, tx)
				if err != nil {
					return err
				}
				if mode != "all" {
					return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
				}
			}
		}
		affected, err := db_helpers.UnassignOrganizationRole(org.ID, target.ID, role.ID, tx)
		if err != nil || affected == 0 {
			return err
		}
		if target.ProfileID != nil && target.ID != user.ID {
			db_helpers.TryNotify(*target.ProfileID, db_enums.NotificationOrganizationMembership, &org.ProfileID, nil, tables.NotificationDetails{OrganizationID: &org.ID, Action: "role_removed", Title: role.Name}, tx)
		}
		return db_helpers.OrganizationAudit(tx, org.ID, user.ID, db_enums.OrganizationAuditMemberRoleRemoved, tables.AuditDetails{TargetUserID: &target.ID, TargetUsername: targetProfile.Username, RoleID: &role.ID, Name: &role.Name})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
