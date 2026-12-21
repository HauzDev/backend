package user_profile_route_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /v1/user/profile
func getProfile(c *gin.Context) {
	var profile *tables.Profile
	var followers, following, affiliates int64
	var reputation int64
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		profile, err = db_helpers.GetProfileByUser(user, tx)
		if err != nil || profile == nil {
			return shared.Err(http.StatusForbidden, api_errors.NeedsProfile)
		}
		if followers, following, err = db_helpers.CountProfileFollows(profile.ID, tx); err != nil {
			return err
		}
		if affiliates, err = db_helpers.CountAffiliatedProfiles(profile.ID, tx); err != nil {
			return err
		}
		reputation, err = db_helpers.GetProfileReputation(profile.ID, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, struct {
		tables.Profile
		FollowersCount  int64 `json:"followers_count"`
		FollowingCount  int64 `json:"following_count"`
		AffiliatesCount int64 `json:"affiliates_count,omitempty"`
		Reputation      int64 `json:"reputation"`
	}{Profile: *profile, FollowersCount: followers, FollowingCount: following, AffiliatesCount: affiliates, Reputation: reputation})
}
