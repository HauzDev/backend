package profiles_username_route_group

import (
	"net/http"

	profiles_username_common "hauz.dev/api/routes/profiles/username/common"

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

// POST /profiles/:username/best-friend (exige que ambos se sigam)
func setBestFriend(c *gin.Context) {
	var body extra.OptionalOrg
	if !shared.BindJSON(c, &body) {
		return
	}
	username := c.Param("username")

	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePermFriends, tx)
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
		if actor.Profile.ID == target.ID {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}

		mutual, err := db_helpers.CountAcceptedFollowsBetween(actor.Profile.ID, target.ID, tx)
		if err != nil {
			return err
		}
		if mutual != 2 {
			return shared.Err(http.StatusForbidden, api_errors.MissingArgs)
		}
		affected, err := db_helpers.SetBestFriend(actor.Profile.ID, target.ID, tx)
		if err != nil {
			return err
		}
		if affected > 0 {
			db_helpers.TryNotify(target.ID, db_enums.NotificationBestFriend, &actor.Profile.ID, nil, tables.NotificationDetails{}, tx)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"is_best_friend": true})
}
