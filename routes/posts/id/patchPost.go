package post_id_routes_group

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	posts_common "hauz.dev/api/routes/posts/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	db "hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	db_tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

const (
	postNotEditable = 1003 // REPOST, GITHUB e EVENT (eventos usam PATCH /events/[id])
	pollNotEditable = 1004 // A postagem tem enquete: só o título pode mudar
)

type patchPostBody struct {
	extra.OptionalOrg
	Title *string                     `json:"title"` // "" remove o título
	Data  []posts_common.PostFragment `json:"data"`  // Substitui todos os fragmentos
}

// PATCH /posts/:id
func patchPost(c *gin.Context) {
	postID, ok := shared.ParamID(c, "id", api_errors.InvalidPost)
	if !ok {
		return
	}
	var body patchPostBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	if body.Title == nil && body.Data == nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	if body.Title != nil {
		t := strings.TrimSpace(*body.Title)
		if utf8.RuneCountInString(t) > posts_common.MaxPostTitleSize {
			shared.Fail(c, http.StatusBadRequest, posts_common.InvalidPostData)
			return
		}
		body.Title = &t
	}
	if body.Data != nil {
		if err := (posts_common.PostBody{Data: body.Data}).Validate(); err != nil {
			shared.Fail(c, http.StatusBadRequest, posts_common.InvalidPostData)
			return
		}
		length := 0
		for _, f := range body.Data {
			if f.Type == db_enums.PostFragmentText {
				length += utf8.RuneCountInString(f.Content)
			}
		}
		if length > 5000 {
			shared.Fail(c, http.StatusBadRequest, posts_common.PostTooLong)
			return
		}
	}

	var updated *db_tables.Post
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}

		post, err := db_helpers.GetPostByIDAndProfile(postID, actor.Profile, tx)
		if be := db_helpers.BlockedByAuthorErr(err); be != nil {
			return be
		}
		if err != nil || post == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidPost)
		}
		if post.ProfileID != actor.Profile.ID {
			return shared.Err(http.StatusForbidden, api_errors.Forbidden)
		}
		// Numa organização, editar postagem de outro membro exige PostEdit.
		if actor.Organization != nil && (post.OrgUserID == nil || *post.OrgUserID != user.ID) &&
			!db_helpers.UserHaveOrganizationPerm(user, actor.Organization, db_enums.OrganizationRolePermPostEdit, tx) {
			return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
		}
		if post.Type != db_enums.PostTypePost && post.Type != db_enums.PostTypeQuote {
			return shared.Err(http.StatusBadRequest, postNotEditable)
		}
		if body.Data != nil {
			for _, f := range post.Fragments {
				if f.Type == db_enums.PostFragmentPoll {
					return shared.Err(http.StatusBadRequest, pollNotEditable)
				}
			}
		}
		if post.CommunityID != nil {
			restricted, err := db_helpers.ProfileRestrictedInCommunity(*post.CommunityID, actor.Profile.ID, tx)
			if err != nil {
				return err
			}
			if restricted {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
		}

		if actor.Organization != nil && (post.OrgUserID == nil || *post.OrgUserID != user.ID) {
			err := db_helpers.OrganizationAudit(tx, actor.Organization.ID, user.ID, db_enums.OrganizationAuditPostEdited, db_tables.AuditDetails{PostID: &post.ID})
			if err != nil {
				return err
			}
		}
		updates := map[string]interface{}{"updated_at": time.Now()}
		if body.Title != nil {
			updates["title"] = *body.Title
		}
		if err := db_helpers.UpdatePostByID(post.ID, updates, tx); err != nil {
			return err
		}
		if body.Data != nil {
			fragments, err := posts_common.ResolveMedia(user.ID, post.ID, body.Data, tx)
			if err != nil {
				return err
			}
			if err := db_helpers.ReplacePostFragments(post.ID, fragments, tx); err != nil {
				return err
			}
			if err := posts_common.MediaErr(db_helpers.AttachPostMedia(post.ID, fragments, tx)); err != nil {
				return err
			}
		}

		updated, err = db_helpers.GetPostByIDAndProfile(post.ID, actor.Profile, tx)
		if be := db_helpers.BlockedByAuthorErr(err); be != nil {
			return be
		}
		if err != nil || updated == nil {
			return shared.Err(http.StatusInternalServerError, api_errors.ServerError)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	shared.PlacePostMedia(c.Request.Context(), updated.ID)
	c.JSON(http.StatusOK, gin.H{"post": updated})
}
