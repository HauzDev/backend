package communities_name_routes_group

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

type communityResponse struct {
	*tables.Community
	Member *tables.CommunityMember `json:"me,omitempty"`
}

// GET /communities/:name (login opcional)
func getCommunity(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var query extra.OptionalOrg
	if err := c.ShouldBindQuery(&query); err != nil || !extra.ValidateCommunityName(name) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var resp communityResponse
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		var profile *tables.Profile
		if user != nil && user.ID != 0 {
			actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, query.OrganizationID, db_enums.OrganizationRolePerm(0), tx)
			if err != nil {
				return err
			}
			profile = actor.Profile
		}

		community, err := db_helpers.GetCommunityByName(name, tx)
		if err != nil {
			return err
		}
		if community == nil || community.ID == 0 {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		canAccess, err := db_helpers.CanProfileAccessCommunityMetadata(community, profile, tx)
		if err != nil {
			return err
		}
		if !canAccess {
			return shared.Err(http.StatusForbidden, api_errors.Forbidden)
		}

		resp.Community = community
		if profile != nil {
			resp.Member, err = db_helpers.GetCommunityMemberByProfile(community, profile, tx)
		}
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}
