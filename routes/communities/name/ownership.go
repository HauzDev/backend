package communities_name_routes_group

import (
	"net/http"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// Códigos das rotas de exclusão, transferência e saída (cada rota usa só os seus).
const (
	ownerCannotLeave = 1001 // leave: o dono não pode sair, transfira ou apague a comunidade
	invalidNewOwner  = 1001 // transfer: o novo dono precisa ser outro membro ativo
	wrongPassword    = 1002 // delete e transfer
)

// ownerActionPayload segue a ação pelo captcha e pelo segundo fator.
type ownerActionPayload struct {
	UserID         uint64  `json:"user_id"`
	Name           string  `json:"name"`
	OrganizationID *uint64 `json:"organization_id,omitempty"`
	NewOwner       string  `json:"new_owner,omitempty"`
}

// checkPassword confere a senha da conta (também quando se age como organização).
func checkPassword(password string, user *tables.User) error {
	if valid, err := extra.PasswordVerify(password, user.Password); err != nil || !valid {
		return shared.Err(http.StatusUnauthorized, wrongPassword)
	}
	return nil
}

// loadOwnedCommunity acha a comunidade e confere que quem age (o perfil do usuário ou a organização) é o dono.
// Com allowStaff, a equipe da plataforma também passa. Devolve o perfil que age.
func loadOwnedCommunity(user *tables.User, name string, orgID *uint64, allowStaff bool, tx *gorm.DB) (*tables.Community, *tables.Profile, error) {
	profile, err := db_helpers.GetProfileByUser(user, tx)
	if err != nil {
		return nil, nil, err
	}
	if profile == nil {
		return nil, nil, shared.Err(http.StatusForbidden, api_errors.NeedsProfile)
	}
	actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePermAdmin, tx)
	if err != nil {
		return nil, nil, err
	}
	community, err := db_helpers.GetCommunityByName(name, tx)
	if err != nil {
		return nil, nil, err
	}
	if community == nil || community.ID == 0 {
		return nil, nil, shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
	}
	staff := false
	if allowStaff {
		if staff, err = db_helpers.IsStaffProfile(profile.ID, tx); err != nil {
			return nil, nil, err
		}
	}
	if community.IsSuspended() && !staff {
		return nil, nil, shared.Err(http.StatusForbidden, api_errors.Suspended)
	}
	if community.OwnerID != actor.Profile.ID && !staff {
		return nil, nil, shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
	}
	return community, actor.Profile, nil
}
