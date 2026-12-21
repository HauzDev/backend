package shared

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
)

// AuthUser devolve a conta logada ou o erro 1.
func AuthUser(c *gin.Context, tx *gorm.DB) (*_db.User, error) {
	user, err := db_helpers.GetAuthedUserFromContext(c, tx)
	if err != nil || user == nil || user.ID == 0 {
		return nil, Err(http.StatusUnauthorized, api_errors.NeedsLogin)
	}
	return user, nil
}

// ActingProfile devolve o perfil com que a pessoa age: o dela ou, com organization_id, o da organização
// (qualquer membro).
func ActingProfile(c *gin.Context, orgID *uint64, tx *gorm.DB) (*_db.Profile, error) {
	user, err := AuthUser(c, tx)
	if err != nil {
		return nil, err
	}
	actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePerm(0), tx)
	if err != nil {
		return nil, err
	}
	return actor.Profile, nil
}

// AuthProfile devolve a conta logada e o perfil dela (erros 1 e 7).
func AuthProfile(c *gin.Context, tx *gorm.DB) (*_db.User, *_db.Profile, error) {
	user, err := AuthUser(c, tx)
	if err != nil {
		return nil, nil, err
	}
	profile, err := db_helpers.GetProfileByUser(user, tx)
	if err != nil {
		return nil, nil, err
	}
	if profile == nil {
		return nil, nil, Err(http.StatusForbidden, api_errors.NeedsProfile)
	}
	return user, profile, nil
}
