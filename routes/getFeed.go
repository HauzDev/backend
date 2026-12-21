package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /feed
func getFeed(c *gin.Context) {
	page, limit := shared.Page(c)
	if c.Query("limit") == "" {
		limit = 10
	}

	tab := c.Query("tab")
	switch tab {
	case "", db_helpers.FeedFollowing, db_helpers.FeedFriends, db_helpers.FeedCommunities, db_helpers.FeedProfile:
	default:
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var feed interface{}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			// Visitante: feed público em cache, igual para todos; é uma página só.
			if page > 0 {
				feed = []any{}
				return nil
			}
			feed, err = db_helpers.GetPublicFeed(tx)
			return err
		}
		profile, err := db_helpers.GetProfileByUser(user, tx)
		if err != nil || profile == nil {
			return shared.Err(http.StatusForbidden, api_errors.NeedsProfile)
		}

		scroll, err := db_helpers.OpenFeedScroll(profile.ID, "home:"+tab, page, tx)
		if err != nil {
			return err
		}
		feed, err = db_helpers.BuildFeedTab(profile.ID, tab, limit, scroll, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, feed)
}
