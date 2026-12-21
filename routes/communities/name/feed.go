package communities_name_routes_group

import (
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

// GET /communities/:name/feed
func getCommunityFeed(c *gin.Context) {
	name := c.Param("name")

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
			// Visitante: só as 5 mais votadas de comunidades públicas.
			community, err := db_helpers.GetCommunityByName(name, tx)
			if err != nil || community == nil {
				return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
			}
			posts, err := db_helpers.TopPublicCommunityPosts(community, 0, tx)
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

		scroll, err := db_helpers.OpenFeedScroll(profile.ID, fmt.Sprintf("community:%d", community.ID), page, tx)
		if err != nil {
			return err
		}
		feed, err = db_helpers.BuildCommunityFeedWithAccess(profile, community, 0, access, limit, scroll, tx)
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
