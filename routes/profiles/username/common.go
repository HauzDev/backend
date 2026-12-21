package profiles_username_route_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	profiles_username_common "hauz.dev/api/routes/profiles/username/common"
	"hauz.dev/api/routes/shared"
)

// blockTarget resolve quem bloqueia (a conta ou a organização) e o perfil de :username.
func blockTarget(c *gin.Context, orgID *uint64, tx *gorm.DB) (*tables.Profile, *tables.Profile, error) {
	user, err := shared.AuthUser(c, tx)
	if err != nil {
		return nil, nil, err
	}
	actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePermFriends, tx)
	if err != nil {
		return nil, nil, err
	}
	target, err := db_helpers.GetProfileByUsername(c.Param("username"), tx)
	if err != nil {
		return nil, nil, err
	}
	if target == nil {
		return nil, nil, shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
	}
	if target.ID == actor.Profile.ID {
		return nil, nil, shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
	}
	return actor.Profile, target, nil
}
