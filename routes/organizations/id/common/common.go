// Package organizations_id_common reúne o que as rotas de /organizations/:id (em qualquer subpasta) compartilham.
package organizations_id_common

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

const (
	OrgMembershipExists  = 1001 // Já convidada ou já é membro
	OrgMembershipMissing = 1002 // Não há esse convite ou vínculo
)

// OrganizationActor devolve o usuário logado e a organização :id, exigindo a permissão nela.
func OrganizationActor(c *gin.Context, orgID uint64, perm db_enums.OrganizationRolePerm, tx *gorm.DB) (*tables.User, *tables.Organization, error) {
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
	if !db_helpers.UserHaveOrganizationPerm(user, org, perm, tx) {
		return nil, nil, shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
	}
	return user, org, nil
}

func OrganizationByUsername(username string, tx *gorm.DB) (*tables.Organization, error) {
	profile, err := db_helpers.GetProfileByUsername(username, tx)
	if err != nil || profile == nil || profile.ID == 0 {
		return nil, shared.Err(http.StatusNotFound, api_errors.InvalidOrganization)
	}
	org, err := db_helpers.GetOrganizationByProfile(*profile, tx)
	if err != nil {
		return nil, err
	}
	if org == nil {
		return nil, shared.Err(http.StatusNotFound, api_errors.InvalidOrganization)
	}
	return org, nil
}
