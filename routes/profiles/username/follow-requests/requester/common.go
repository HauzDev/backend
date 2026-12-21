package profiles_username_follow_requests_requester_route_group

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	profiles_username_common "hauz.dev/api/routes/profiles/username/common"
	"hauz.dev/api/routes/shared"
)

// pendingRequest confere que :username é o perfil de quem age e acha o perfil de :requester.
func pendingRequest(c *gin.Context, orgID *uint64, tx *gorm.DB) (target, requester *tables.Profile, err error) {
	user, err := db_helpers.GetAuthedUserFromContext(c, tx)
	if err != nil {
		return nil, nil, err
	}
	if user == nil || user.ID == 0 {
		return nil, nil, shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
	}
	actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePermFriends, tx)
	if err != nil {
		return nil, nil, err
	}
	target, err = db_helpers.GetProfileByUsername(c.Param("username"), tx)
	if err != nil {
		return nil, nil, err
	}
	if target == nil {
		return nil, nil, shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
	}
	if actor.Profile.ID != target.ID {
		return nil, nil, shared.Err(http.StatusForbidden, api_errors.Forbidden)
	}
	requester, err = db_helpers.GetProfileByUsername(strings.TrimSpace(c.Param("requester")), tx)
	if err != nil {
		return nil, nil, err
	}
	if requester == nil {
		return nil, nil, shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
	}
	return target, requester, nil
}
