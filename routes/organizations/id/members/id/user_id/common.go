package organizations_id_members_id_user_id_routes_group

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

const maxAllowedCommunities = 100

type communitiesAccess struct {
	Restricted  bool     `json:"restricted"`
	Communities []string `json:"communities"`
}

// accessTarget valida quem pede (gerenciar membros, ou o próprio membro em leituras) e devolve o alvo.
func accessTarget(c *gin.Context, tx *gorm.DB, write bool) (*tables.User, *tables.OrganizationMember, error) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return nil, nil, nil
	}
	targetID, ok := shared.ParamID(c, "user_id", api_errors.MissingArgs)
	if !ok {
		return nil, nil, nil
	}
	user, err := shared.AuthUser(c, tx)
	if err != nil {
		return nil, nil, err
	}
	org, err := db_helpers.GetOrganizationByID(orgID, tx)
	if err != nil {
		return nil, nil, err
	}
	if org == nil {
		return nil, nil, shared.Err(http.StatusNotFound, api_errors.InvalidOrganization)
	}
	caller, err := db_helpers.GetOrganizationMemberByUserAndOrganization(user, org, tx)
	if err != nil {
		return nil, nil, err
	}
	if caller == nil || caller.Status != "accepted" {
		return nil, nil, shared.Err(http.StatusForbidden, api_errors.InvalidOrganization)
	}
	self := targetID == user.ID
	if (write || !self) && !db_helpers.UserHaveOrganizationPerm(user, org, db_enums.OrganizationRolePermManageMembers, tx) {
		return nil, nil, shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
	}
	target, err := db_helpers.GetOrganizationMemberByUserAndOrganization(&tables.User{TableID: tables.TableID{ID: targetID}}, org, tx)
	if err != nil {
		return nil, nil, err
	}
	if target == nil {
		return nil, nil, shared.Err(http.StatusNotFound, api_errors.MissingArgs)
	}
	if write {
		top := func(m *tables.OrganizationMember) (uint8, error) {
			roles, err := db_helpers.GetOrganizationMemberRoles(m, tx)
			if err != nil {
				return 0, err
			}
			best := uint8(255)
			for _, r := range roles {
				best = min(best, r.Position)
			}
			return best, nil
		}
		callerTop, err := top(caller)
		if err != nil {
			return nil, nil, err
		}
		targetTop, err := top(target)
		if err != nil {
			return nil, nil, err
		}
		if targetTop <= callerTop && !caller.Staff {
			return nil, nil, shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
		}
	}
	return user, target, nil
}

// leave tira a própria conta da organização. O dono não sai: apague a organização.
func leave(tx *gorm.DB, org *tables.Organization, user *tables.User) error {
	isOwner, err := db_helpers.IsOrganizationOwnerRole(org.ID, user.ID, tx)
	if err != nil {
		return err
	}
	if isOwner {
		return shared.Err(http.StatusForbidden, api_errors.Forbidden)
	}
	affected, err := db_helpers.DeleteOrganizationMember(org.ID, user.ID, tx)
	if err != nil {
		return err
	}
	if affected == 0 {
		return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
	}
	return db_helpers.OrganizationAudit(tx, org.ID, user.ID, db_enums.OrganizationAuditMemberRemoved, tables.AuditDetails{TargetUserID: &user.ID})
}

// notifyMembership avisa o perfil da conta sobre uma mudança na participação dela.
func notifyMembership(org *tables.Organization, userID uint64, action string, tx *gorm.DB) error {
	member, err := db_helpers.GetUserByID(userID, tx)
	if err != nil || member == nil || member.ProfileID == nil {
		return err
	}
	db_helpers.TryNotify(*member.ProfileID, db_enums.NotificationOrganizationMembership, &org.ProfileID, nil, tables.NotificationDetails{OrganizationID: &org.ID, Action: action}, tx)
	return nil
}
