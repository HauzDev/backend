package user_profile_affiliation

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
	alreadyAffiliated = 1001 // Já há uma filiação (use PATCH para trocar) ou já é essa organização
	notAffiliated     = 1002 // Não há filiação
)

type affiliationRequest struct {
	Username       string  `json:"username"`        // organização à qual se filiar
	OrganizationID *uint64 `json:"organization_id"` // agir como esta organização
}

// affiliationActor devolve o usuário logado e o perfil que se filia: o dele, ou o da organização orgID
// (permissão Editar perfil).
func affiliationActor(c *gin.Context, orgID *uint64, tx *gorm.DB) (*tables.User, *tables.Profile, error) {
	user, err := db_helpers.GetAuthedUserFromContext(c, tx)
	if err != nil {
		return nil, nil, err
	}
	if user == nil || user.ID == 0 {
		return nil, nil, shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
	}
	if orgID == nil {
		profile, err := db_helpers.GetProfileByUser(user, tx)
		if err != nil || profile == nil {
			return nil, nil, shared.Err(http.StatusForbidden, api_errors.NeedsProfile)
		}
		return user, profile, nil
	}
	org, err := db_helpers.GetOrganizationByID(*orgID, tx)
	if err != nil {
		return nil, nil, err
	}
	if org == nil {
		return nil, nil, shared.Err(http.StatusNotFound, api_errors.InvalidOrganization)
	}
	if !db_helpers.UserHaveOrganizationPerm(user, org, db_enums.OrganizationRolePermProfileEdit, tx) {
		return nil, nil, shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
	}
	profile, err := db_helpers.GetProfileByOrganization(org, tx)
	if err != nil || profile == nil {
		return nil, nil, shared.Err(http.StatusNotFound, api_errors.InvalidOrganization)
	}
	return user, profile, nil
}

// affiliate filia o perfil à organização de username e devolve o username dela. Basta o perfil ser
// membro aceito.
func affiliate(user *tables.User, profile *tables.Profile, body affiliationRequest, tx *gorm.DB) (*string, error) {
	target, err := db_helpers.GetProfileByUsername(body.Username, tx)
	if err != nil || target == nil || target.ID == 0 {
		return nil, shared.Err(http.StatusNotFound, api_errors.InvalidOrganization)
	}
	org, err := db_helpers.GetOrganizationByProfile(*target, tx)
	if err != nil {
		return nil, err
	}
	if org == nil {
		return nil, shared.Err(http.StatusNotFound, api_errors.InvalidOrganization)
	}
	member, err := db_helpers.IsProfileMemberOfOrganization(profile.ID, org.ID, tx)
	if err != nil {
		return nil, err
	}
	if !member {
		return nil, shared.Err(http.StatusForbidden, api_errors.InvalidOrganization)
	}
	if org.IsSuspended() {
		return nil, shared.Err(http.StatusForbidden, api_errors.Suspended)
	}
	if err := db_helpers.SetProfileAffiliation(profile.ID, &org.ID, tx); err != nil {
		return nil, err
	}
	if body.OrganizationID != nil {
		if err := db_helpers.OrganizationAudit(tx, *body.OrganizationID, user.ID, db_enums.OrganizationAuditAffiliationChanged, tables.AuditDetails{TargetOrganizationID: &org.ID}); err != nil {
			return nil, err
		}
	}
	return &target.Username, nil
}
