package communities_name_channels_id_routes_group

import (
	"errors"
	"fmt"
	"net/http"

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

// GET /communities/:name/channels/:id/feed
func getChannelFeed(c *gin.Context) {
	name := c.Param("name")
	channelID, ok := shared.ParamID(c, "id", api_errors.MissingArgs)
	if !ok {
		return
	}

	var query extra.OptionalOrg
	if c.ShouldBindQuery(&query) != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	page, limit := shared.Page(c)

	var feed *[]tables.Post
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			// Visitante: só as 5 mais votadas de canais de comunidades públicas.
			community, err := db_helpers.GetCommunityByName(name, tx)
			if err != nil || community == nil {
				return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
			}
			posts, err := db_helpers.TopPublicCommunityPosts(community, channelID, tx)
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return shared.Err(http.StatusNotFound, 1001)
			}
			if err != nil {
				return shared.Err(http.StatusForbidden, api_errors.Forbidden)
			}
			if page > 0 {
				posts = []tables.Post{}
			}
			feed = &posts
			return nil
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, query.OrganizationID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}
		profile := actor.Profile
		if profile == nil {
			return shared.Err(http.StatusForbidden, api_errors.NeedsProfile)
		}
		var access *db_helpers.AccessSet
		if query.OrganizationID != nil && !db_helpers.IsStaffAdmin(user) {
			orgAccess, err := db_helpers.GetOrgAccess(*query.OrganizationID, user.ID, tx)
			if err != nil {
				return err
			}
			access = &orgAccess.Channels
		}

		community, err := db_helpers.GetCommunityByName(name, tx)
		if err != nil || community == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}

		scroll, err := db_helpers.OpenFeedScroll(profile.ID, fmt.Sprintf("channel:%d", channelID), page, tx)
		if err != nil {
			return err
		}
		feed, err = db_helpers.BuildCommunityFeedWithAccess(profile, community, channelID, access, limit, scroll, tx)
		if errors.Is(err, gorm.ErrRecordNotFound) && channelID != 0 {
			return shared.Err(http.StatusNotFound, 1001) // sem perm para ver o canal = canal inexistente
		}
		if err != nil {
			return shared.Err(http.StatusForbidden, api_errors.Forbidden)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, feed)
}
