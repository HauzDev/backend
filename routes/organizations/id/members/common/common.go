// Package organizations_members_common reúne o que as rotas de /organizations/:id/members compartilham.
package organizations_members_common

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// InviteContext confere a sessão, a organização :id e que a conta convidada existe.
func InviteContext(c *gin.Context, orgID, targetID uint64, tx *gorm.DB) (*tables.User, *tables.Organization, error) {
	user, err := db_helpers.GetAuthedUserFromContext(c, tx)
	if err != nil {
		return nil, nil, err
	}
	if user == nil || user.ID == 0 {
		return nil, nil, shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
	}
	org, err := db_helpers.GetOrganizationByID(orgID, tx)
	if err != nil {
		return nil, nil, err
	}
	if org == nil {
		return nil, nil, shared.Err(http.StatusNotFound, api_errors.InvalidOrganization)
	}
	targetExists, err := db_helpers.UserExists(targetID, tx)
	if err != nil {
		return nil, nil, err
	}
	if !targetExists {
		return nil, nil, shared.Err(http.StatusNotFound, api_errors.MissingArgs)
	}
	return user, org, nil
}

// InviteMember convida targetID para org (exige gerenciar membros). O convite herda as restrições de quem convida.
func InviteMember(user *tables.User, org *tables.Organization, targetID uint64, tx *gorm.DB) error {
	now := time.Now().UTC()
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
	existing, err := db_helpers.CountOrganizationMember(org.ID, targetID, tx)
	if err != nil {
		return err
	}
	if existing > 0 {
		return shared.Err(http.StatusConflict, api_errors.MissingArgs)
	}
	settings, err := db_helpers.GetUserSettings(targetID, tx)
	if err != nil {
		return err
	}
	if !settings.AllowOrganizationInvites {
		// O usuário desativou convites de organizações (PATCH /user/me/privacy).
		return shared.Err(http.StatusForbidden, api_errors.Forbidden)
	}
	if err := db_helpers.CreateOrganizationInvite(org.ID, targetID, now, tx); err != nil {
		return err
	}
	// Convite feito por alguém restrito herda a restrição (soma das listas de quem convida).
	access, err := db_helpers.GetOrgAccess(org.ID, user.ID, tx)
	if err != nil {
		return err
	}
	for kind, set := range map[string]*db_helpers.AccessSet{tables.OrgAccessTargetCommunity: &access.Communities, tables.OrgAccessTargetChannel: &access.Channels} {
		mode, ids := set.Materialize()
		if mode == "" {
			continue
		}
		if err := db_helpers.SetOrgAccessPolicy(org.ID, tables.OrgAccessSubjectMember, targetID, kind, mode, ids, tx); err != nil {
			return err
		}
	}
	if err := notifyInvite(org, targetID, tx); err != nil {
		return err
	}
	return db_helpers.OrganizationAudit(tx, org.ID, user.ID, db_enums.OrganizationAuditMemberInvited, tables.AuditDetails{TargetUserID: &targetID})
}

// notifyInvite avisa o perfil do convidado. Conta sem perfil vê o convite em GET /organizations/invites.
func notifyInvite(org *tables.Organization, targetID uint64, tx *gorm.DB) error {
	invited, err := db_helpers.GetUserByID(targetID, tx)
	if err != nil || invited == nil || invited.ProfileID == nil {
		return err
	}
	// Notificação é melhor esforço: o savepoint evita que uma falha aborte a transação.
	_ = tx.Transaction(func(sp *gorm.DB) error {
		return db_helpers.Notify(*invited.ProfileID, db_enums.NotificationOrganizationInvite, &org.ProfileID, nil, tables.NotificationDetails{OrganizationID: &org.ID}, sp)
	})
	return nil
}
