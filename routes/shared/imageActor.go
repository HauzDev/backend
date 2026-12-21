package shared

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
)

// ImageActor devolve a conta e quem age nas rotas de envio: o corpo é o arquivo, então
// organization_id vem na query.
func ImageActor(c *gin.Context, perm db_enums.OrganizationRolePerm, tx *gorm.DB) (*_db.User, *db_helpers.AuthUserOrOrgType, error) {
	user, err := AuthUser(c, tx)
	if err != nil {
		return nil, nil, err
	}
	var orgID *uint64
	if value := c.Query("organization_id"); value != "" {
		id, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return nil, nil, Err(http.StatusBadRequest, api_errors.InvalidOrganization)
		}
		orgID = &id
	}
	actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, perm, tx)
	return user, actor, err
}

// ImageCommunity devolve a comunidade da rota, se quem age pode gerenciá-la.
func ImageCommunity(c *gin.Context, tx *gorm.DB) (*_db.User, *_db.Community, error) {
	user, actor, err := ImageActor(c, db_enums.OrganizationRolePerm(0), tx)
	if err != nil {
		return nil, nil, err
	}
	community, err := db_helpers.GetCommunityByName(strings.TrimSpace(c.Param("name")), tx)
	if err != nil {
		return nil, nil, err
	}
	if community == nil {
		return nil, nil, Err(http.StatusNotFound, api_errors.InvalidCommunity)
	}
	staff, err := db_helpers.IsStaffProfile(actor.Profile.ID, tx)
	if err != nil {
		return nil, nil, err
	}
	if community.IsSuspended() && !staff {
		return nil, nil, Err(http.StatusForbidden, api_errors.Suspended)
	}
	if !db_helpers.ProfileHasCommunityPermission(actor.Profile, community, db_enums.CommunityPermManage, tx) {
		return nil, nil, Err(http.StatusForbidden, api_errors.NoCommunityPerm)
	}
	return user, community, nil
}
