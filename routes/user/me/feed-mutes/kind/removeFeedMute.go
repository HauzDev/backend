package user_me_feed_mutes_kind

import (
	"net/http"

	user_me_feed_mutes_common "hauz.dev/api/routes/user/me/feed-mutes/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// DELETE /v1/user/me/feed-mutes/:kind/:target?organization_id=
func removeFeedMute(c *gin.Context) {
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	kind := c.Param("kind")
	if !user_me_feed_mutes_common.FeedMuteKinds[kind] {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}
		target, err := db_helpers.ResolveFeedMuteTarget(kind, c.Param("target"), tx)
		if err != nil || target == 0 {
			return err
		}
		return db_helpers.RemoveFeedMute(actor.Profile.ID, kind, target, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
