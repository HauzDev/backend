package communities_name_channels_id_routes_group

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

// GET /communities/:name/channels/:id (login opcional)
func getChannel(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var query extra.OptionalOrg
	if c.ShouldBindQuery(&query) != nil || !extra.ValidateCommunityName(name) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	channelID, ok := shared.ParamID(c, "id", api_errors.MissingArgs)
	if !ok {
		return
	}

	var channel *tables.CommunityChannel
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
		var member *tables.CommunityMember
		if profile != nil {
			member, err = db_helpers.ViewerMember(community, profile, tx)
			if err != nil {
				return err
			}
		}

		channel, err = db_helpers.GetCommunityChannelByID(channelID, community, member, tx)
		if err != nil {
			return shared.Err(http.StatusForbidden, api_errors.Forbidden)
		}
		if channel == nil {
			return shared.Err(http.StatusNotFound, 1001)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, channel)
}
