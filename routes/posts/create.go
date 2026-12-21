package post_routes_group

import (
	"errors"
	"net/http"

	posts_common "hauz.dev/api/routes/posts/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	hauzdb "hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	db_tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	. "hauz.dev/api/extra/errorz"
	"hauz.dev/api/routes/shared"
)

func createPost(c *gin.Context) {
	var body posts_common.PostBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": api_errors.MissingArgs, "timestamp": extra.GetTime()})
		return
	}

	// Sequência é só de postagem nova: um comentário vai sozinho.
	if body.Validate() != nil || body.ValidateReplies() != nil || (body.ParentID != nil && len(body.Replies) > 0) {
		c.JSON(http.StatusBadRequest, gin.H{"code": posts_common.InvalidPostData, "timestamp": extra.GetTime()})
		return
	}

	var db = hauzdb.GetWriteDB()
	contents := [][]posts_common.PostFragment{body.Data}
	for _, reply := range body.Replies {
		contents = append(contents, reply.Data)
	}
	// Cada um tem o limite de uma postagem; o envio inteiro, o de threadTextFactor delas.
	total := 0
	for _, fragments := range contents {
		length, code := posts_common.CheckContent(fragments)
		if total += length; code == 0 && total > posts_common.ThreadTextFactor*posts_common.MaxPostTextSize {
			code = posts_common.PostTooLong
		}
		if code != 0 {
			c.JSON(http.StatusBadRequest, gin.H{"code": code, "timestamp": extra.GetTime()})
			return
		}
	}

	var createdPost *db_tables.Post
	var txErr = db.Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}
		if user == nil || user.ID == 0 {
			return &TypedTxErr{Status: http.StatusUnauthorized, Code: api_errors.NeedsLogin}
		}
		var profile *db_tables.Profile
		if body.OrganizationID != nil {
			org, err := db_helpers.GetOrganizationByID(*body.OrganizationID, tx)
			if err != nil || org == nil {
				return &TypedTxErr{Status: http.StatusBadRequest, Code: api_errors.InvalidOrganization}
			}
			if !db_helpers.UserHaveOrganizationPerm(user, org, db_enums.OrganizationRolePermPost, tx) {
				return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.NoOrganizationPerm}
			}
			profile, err = db_helpers.GetProfileByOrganization(org, tx)
			if err != nil || profile == nil {
				return &TypedTxErr{Status: http.StatusBadRequest, Code: api_errors.InvalidOrganization}
			}
		} else {
			profile, err = db_helpers.GetProfileByUser(user, tx)
			if err != nil || profile == nil {
				return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.NeedsProfile}
			}
		}

		var community *db_tables.Community
		if body.Community != nil {
			community, err = db_helpers.GetCommunityByName(*body.Community, tx)
			if err != nil || community == nil {
				return &TypedTxErr{Status: http.StatusBadRequest, Code: api_errors.InvalidCommunity}
			}
		} else if body.ChannelID != nil {
			return &TypedTxErr{Status: http.StatusBadRequest, Code: api_errors.InvalidCommunity}
		}
		channelID := body.ChannelID

		if body.ParentID != nil {
			parentPost, err := db_helpers.GetPostByIDAndProfile(*body.ParentID, profile, tx)
			if be := db_helpers.BlockedByAuthorErr(err); be != nil {
				return be
			}
			if err != nil || parentPost == nil {
				return &TypedTxErr{Status: http.StatusBadRequest, Code: api_errors.InvalidPost}
			}
			if parentPost.Type == db_enums.PostTypeEvent {
				return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.Forbidden}
			}
			canComment, err := db_helpers.AudienceAllows(&parentPost.Profile, profile.ID, parentPost.Profile.CommentsFrom, tx)
			if err != nil {
				return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
			}
			if !canComment {
				return &TypedTxErr{Status: http.StatusForbidden, Code: posts_common.CommentsNotAllowed}
			}
			if parentPost.CommunityID == nil {
				// Comentário em postagem de perfil não vai para comunidade.
				community, channelID = nil, nil
			} else {
				if community != nil && community.ID != *parentPost.CommunityID {
					return &TypedTxErr{Status: http.StatusBadRequest, Code: api_errors.Forbidden}
				}
				community, err = db_helpers.GetCommunityByID(*parentPost.CommunityID, tx)
				if err != nil || community == nil {
					return &TypedTxErr{Status: http.StatusBadRequest, Code: api_errors.InvalidCommunity}
				}
				// O comentário fica no canal da postagem pai.
				if parentPost.CommunityChannelID == nil || (channelID != nil && *channelID != *parentPost.CommunityChannelID) {
					return &TypedTxErr{Status: http.StatusBadRequest, Code: posts_common.ChannelRequired}
				}
				channelID = parentPost.CommunityChannelID
			}
		}

		var channel *db_tables.CommunityChannel
		if community != nil {
			permission := db_enums.CommunityPermPost
			if body.ParentID != nil {
				permission = db_enums.CommunityPermComment
			}
			if channel, err = posts_common.CommunityChannel(community, channelID, profile, permission, tx); err != nil {
				return err
			}
		}
		// As continuações são comentários: pedem também essa permissão no canal.
		if channel != nil && len(body.Replies) > 0 && !db_helpers.ProfileHasPermissionCommunity(channel.Permissions, db_enums.CommunityPermComment) {
			return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.NoCommunityPerm}
		}
		body.Type = db_enums.PostTypePost
		data, err := posts_common.ResolveMedia(user.ID, 0, body.Data, tx)
		if err != nil {
			return err
		}
		post, err := db_helpers.CreatePost(data, profile, user, community, channel, body.Title, body.Type, body.ParentID, tx)
		if err != nil {
			return err
		}
		if err := posts_common.MediaErr(db_helpers.AttachPostMedia(post.ID, post.Fragments, tx)); err != nil {
			return err
		}

		var skip []uint64
		if body.ParentID != nil {
			parentAuthorID, err := db_helpers.GetPostAuthorID(*body.ParentID, tx)
			if err != nil {
				return err
			}
			db_helpers.TryNotifyPost(parentAuthorID, db_enums.NotificationComment, profile.ID, post, tx)
			skip = append(skip, parentAuthorID)
		}
		db_helpers.TryNotifyMentions(post, profile.ID, tx, skip...)

		last := post
		for _, reply := range body.Replies {
			parentID := last.ID
			replyData, err := posts_common.ResolveMedia(user.ID, 0, reply.Data, tx)
			if err != nil {
				return err
			}
			next, err := db_helpers.CreatePost(replyData, profile, user, community, channel, nil, body.Type, &parentID, tx)
			if err != nil {
				return err
			}
			if err := posts_common.MediaErr(db_helpers.AttachPostMedia(next.ID, next.Fragments, tx)); err != nil {
				return err
			}
			db_helpers.TryNotifyMentions(next, profile.ID, tx)
			post.Thread = append(post.Thread, *next)
			last = next
		}

		createdPost = post
		return nil
	})
	posts_common.PunishHoneypot(c, txErr)
	if txErr != nil {
		var apiErr *TypedTxErr
		if errors.As(txErr, &apiErr) {
			c.JSON(apiErr.Status, gin.H{"code": apiErr.Code, "timestamp": extra.GetTime()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": api_errors.ServerError, "timestamp": extra.GetTime()})
		return
	}
	ids := []uint64{createdPost.ID}
	for _, reply := range createdPost.Thread {
		ids = append(ids, reply.ID)
	}
	shared.PlacePostMedia(c.Request.Context(), ids...)
	c.JSON(http.StatusCreated, gin.H{"post": createdPost})
}
