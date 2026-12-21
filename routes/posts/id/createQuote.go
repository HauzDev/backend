package post_id_routes_group

import (
	"net/http"
	"unicode/utf8"

	posts_common "hauz.dev/api/routes/posts/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// POST /posts/:id/quote
func createQuote(c *gin.Context) {
	postID, ok := shared.ParamID(c, "id", api_errors.InvalidPost)
	if !ok {
		return
	}
	var body posts_common.PostBody
	if err := c.ShouldBindJSON(&body); err != nil || body.Validate() != nil {
		shared.Fail(c, http.StatusBadRequest, posts_common.InvalidPostData)
		return
	}
	textLength := 0
	for _, fragment := range body.Data {
		if fragment.Type == db_enums.PostFragmentText {
			textLength += utf8.RuneCountInString(fragment.Content)
		}
	}
	if textLength > 5000 {
		shared.Fail(c, http.StatusBadRequest, posts_common.PostTooLong)
		return
	}

	var quote *tables.Post
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePermPost, tx)
		if err != nil {
			return err
		}

		original, err := db_helpers.GetPostByIDAndProfile(postID, actor.Profile, tx)
		if be := db_helpers.BlockedByAuthorErr(err); be != nil {
			return be
		}
		if err != nil || original == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidPost)
		}
		if ok, err := db_helpers.CanInteractInPostCommunity(original, actor.Profile.ID, tx); err != nil {
			return err
		} else if !ok {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}

		community, channel, err := posts_common.ShareDestination(original, body.Community, body.ChannelID, actor.Profile, tx)
		if err != nil {
			return err
		}
		data, err := posts_common.ResolveMedia(user.ID, 0, body.Data, tx)
		if err != nil {
			return err
		}
		quote, err = db_helpers.CreatePost(data, actor.Profile, user, community, channel, body.Title, db_enums.PostTypeQuote, &original.ID, tx)
		if err != nil {
			return err
		}
		if err := posts_common.MediaErr(db_helpers.AttachPostMedia(quote.ID, quote.Fragments, tx)); err != nil {
			return err
		}
		db_helpers.TryNotifyPost(original.ProfileID, db_enums.NotificationQuote, actor.Profile.ID, quote, tx)
		db_helpers.TryNotifyMentions(quote, actor.Profile.ID, tx, original.ProfileID)
		quote.Parent = original
		db_helpers.AttachOriginal(quote, actor.Profile, tx)
		return nil
	})
	if err != nil {
		posts_common.PunishHoneypot(c, err)
		shared.FailErr(c, err)
		return
	}
	shared.PlacePostMedia(c.Request.Context(), quote.ID)
	c.JSON(http.StatusCreated, gin.H{"post": quote})
}
