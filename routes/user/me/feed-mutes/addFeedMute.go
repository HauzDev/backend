package user_me_feed_mutes

import (
	"net/http"

	user_me_feed_mutes_common "hauz.dev/api/routes/user/me/feed-mutes/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

type feedMuteBody struct {
	OrganizationID *uint64 `json:"organization_id"`
	Kind           string  `json:"kind" binding:"required"`   // COMMUNITY, CHANNEL, PROFILE ou POST
	Target         string  `json:"target" binding:"required"` // nome, ID ou username, conforme o tipo
}

// PUT /v1/user/me/feed-mutes
func addFeedMute(c *gin.Context) {
	var body feedMuteBody
	if !shared.BindJSON(c, &body) {
		return
	}
	if !user_me_feed_mutes_common.FeedMuteKinds[body.Kind] || body.Target == "" {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}
		target, err := db_helpers.ResolveFeedMuteTarget(body.Kind, body.Target, tx)
		if err != nil {
			return err
		}
		if target == 0 || (body.Kind == _db.FeedMuteProfile && target == actor.Profile.ID) {
			return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
		}
		return db_helpers.AddFeedMute(actor.Profile.ID, body.Kind, target, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
