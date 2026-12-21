package profiles_username_following_route_group

import (
	"net/http"

	profiles_username_common "hauz.dev/api/routes/profiles/username/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /profiles/:username/following?organization_id=
// Relação entre você (ou a organização) e o perfil.
func getRelationWithMe(c *gin.Context) {
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	username := c.Param("username")

	var resp gin.H
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}
		target, err := db_helpers.GetProfileByUsername(username, tx)
		if err != nil {
			return err
		}
		if target == nil {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
		if target.ID == actor.Profile.ID {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}

		mine, err := db_helpers.GetFollow(actor.Profile.ID, target.ID, tx)
		if err != nil {
			return err
		}
		theirs, err := db_helpers.GetFollow(target.ID, actor.Profile.ID, tx)
		if err != nil {
			return err
		}
		friends := mine != nil && theirs != nil && mine.Status == "accepted" && theirs.Status == "accepted"
		resp = gin.H{
			"you_follow":       profiles_username_common.FollowStatus(mine),
			"follows_you":      profiles_username_common.FollowStatus(theirs),
			"friends":          friends,
			"you_marked_best":  mine != nil && mine.IsBestFriend,
			"they_marked_best": theirs != nil && theirs.IsBestFriend,
			"best_friends":     friends && mine.IsBestFriend && theirs.IsBestFriend,
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}
