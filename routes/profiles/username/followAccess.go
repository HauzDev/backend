package profiles_username_route_group

import (
	"net/http"

	profiles_username_common "hauz.dev/api/routes/profiles/username/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// followListAccess valida quem pode ver as listas de seguidores/seguidos de :username e devolve o
// perfil alvo e o ID de quem está vendo. O próprio perfil e a staff sempre podem.
func followListAccess(c *gin.Context, orgID *uint64, tx *gorm.DB) (*tables.Profile, uint64, error) {
	user, err := db_helpers.GetAuthedUserFromContext(c, tx)
	if err != nil {
		return nil, 0, err
	}
	if user == nil || user.ID == 0 {
		return nil, 0, shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
	}
	actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePerm(0), tx)
	if err != nil {
		return nil, 0, err
	}
	viewerID := actor.Profile.ID
	target, err := db_helpers.GetProfileByUsername(c.Param("username"), tx)
	if err != nil {
		return nil, 0, err
	}
	if target == nil {
		return nil, 0, shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
	}
	staff, err := db_helpers.IsStaffProfile(viewerID, tx)
	if err != nil {
		return nil, 0, err
	}
	if target.ID == viewerID || staff {
		return target, viewerID, nil
	}
	blocked, err := db_helpers.HasBlocked(target.ID, viewerID, tx)
	if err != nil {
		return nil, 0, err
	}
	if blocked {
		return nil, 0, shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
	}
	org, err := db_helpers.GetOrganizationByProfile(*target, tx)
	if err != nil {
		return nil, 0, err
	}
	if org != nil && org.IsSuspended() {
		member, err := db_helpers.IsUserOrganizationMember(user, org, tx)
		if err != nil {
			return nil, 0, err
		}
		if !member {
			return nil, 0, shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
	}
	visible, err := db_helpers.CanSeeProfileContent(target, viewerID, tx)
	if err != nil {
		return nil, 0, err
	}
	if !visible || target.HideFollowRelations {
		return nil, 0, shared.Err(http.StatusForbidden, profiles_username_common.RelationHidden)
	}
	return target, viewerID, nil
}
