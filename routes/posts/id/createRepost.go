package post_id_routes_group

import (
	"net/http"

	posts_common "hauz.dev/api/routes/posts/common"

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

type repostBody struct {
	extra.OptionalOrg
	Community *string `json:"community"`
	ChannelID *uint64 `json:"channel_id"`
}

// POST /posts/:id/repost
func createRepost(c *gin.Context) {
	postID, ok := shared.ParamID(c, "id", api_errors.InvalidPost)
	if !ok {
		return
	}
	var body repostBody
	if !shared.BindJSON(c, &body) {
		return
	}

	var repost *tables.Post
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
		repost, err = db_helpers.CreatePost(nil, actor.Profile, user, community, channel, nil, db_enums.PostTypeRepost, &original.ID, tx)
		if err != nil {
			return err
		}
		// O aviso aponta para a postagem original, para um repost refeito não avisar de novo.
		db_helpers.TryNotify(original.ProfileID, db_enums.NotificationRepost, &actor.Profile.ID, &original.ID, tables.NotificationDetails{}, tx)
		repost.Parent = original
		db_helpers.AttachOriginal(repost, actor.Profile, tx)
		return nil
	})
	if err != nil {
		posts_common.PunishHoneypot(c, err)
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"post": repost})
}
