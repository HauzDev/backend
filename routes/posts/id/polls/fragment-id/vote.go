package post_id_polls_fragment_id_routes_group

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	db_tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"

	. "hauz.dev/api/db"
	. "hauz.dev/api/extra"
	. "hauz.dev/api/extra/errorz"
)

type voteInPollBody struct {
	OptionalOrg
	OptionId uint64 `json:"option_id" binding:"required"`
}

var (
	voteInvalidFragment = &TypedTxErr{Status: http.StatusNotFound, Code: 1001}
	voteInvalidOption   = &TypedTxErr{Status: http.StatusNotFound, Code: 1002}
	voteAlreadyVoted    = &TypedTxErr{Status: http.StatusForbidden, Code: 1003}
	votePollEnded       = &TypedTxErr{Status: http.StatusForbidden, Code: 1004}
)

func voteInPoll(c *gin.Context) {
	var body voteInPollBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": api_errors.MissingArgs, "timestamp": GetTime()})
		return
	}
	var db = GetWriteDB()
	postId := c.Param("id")
	postIdn, err := ConvStringToUint64(postId)
	if err != nil || postIdn == 0 {
		c.JSON(404, gin.H{
			"code":      api_errors.InvalidPost,
			"timestamp": GetTime(),
		})
		return
	}
	fragmentId := c.Param("fragment-id")
	fragmentIdn, err := ConvStringToUint64(fragmentId)
	if err != nil || fragmentIdn == 0 {
		c.JSON(404, gin.H{
			"code":      api_errors.InvalidPost,
			"timestamp": GetTime(),
		})
		return
	}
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
			org, err := db_helpers.GetOrganizationByUser(*body.OrganizationID, user, tx)
			if err != nil || org == nil || org.ID == 0 {
				return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.InvalidOrganization}
			}
			if !db_helpers.UserHaveOrganizationPerm(user, org, db_enums.OrganizationRolePermPollVote, tx) {
				return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.NoOrganizationPerm}
			}
			profile, err = db_helpers.GetProfileByOrganization(org, tx)
			if err != nil || profile == nil || profile.ID == 0 {
				return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.InvalidOrganization}
			}
		} else {
			profile, err = db_helpers.GetProfileByUser(user, tx)
			if err != nil || profile == nil || profile.ID == 0 {
				return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.NeedsProfile}
			}
		}

		post, err := db_helpers.GetPostByIDAndProfile(postIdn, profile, tx)
		if be := db_helpers.BlockedByAuthorErr(err); be != nil {
			return be
		}
		if err != nil || post == nil {
			return &TypedTxErr{Status: http.StatusNotFound, Code: api_errors.InvalidPost}
		}

		if ok, err := db_helpers.CanInteractInPostCommunity(post, profile.ID, tx); err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		} else if !ok {
			return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.NoCommunityPerm}
		}

		fragment, err := db_helpers.GetPostFragmentByIdAndProfile(postIdn, fragmentIdn, *profile, tx)
		if err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}
		if fragment == nil || fragment.Type != db_enums.PostFragmentPoll {
			return voteInvalidFragment
		}
		if fragment.EndsAt != nil && fragment.EndsAt.Before(time.Now()) {
			return votePollEnded
		}
		option, err := db_helpers.GetPostPollOptionByIdAndPoll(body.OptionId, fragment, post, tx)
		if err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}
		if option == nil {
			return voteInvalidOption
		}

		userVote, err := db_helpers.GetPostPollVoteByProfilePollAndPost(profile, fragment, post, tx)
		if err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}
		if userVote != nil {
			return voteAlreadyVoted
		}

		vote, err := db_helpers.CreatePostPollVote(profile, fragment, post, option, tx)
		if err != nil || vote == nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}
		// Sem autor: o aviso não revela quem votou.
		if post.ProfileID != profile.ID {
			db_helpers.TryNotify(post.ProfileID, db_enums.NotificationPollVote, nil, &post.ID, db_tables.NotificationDetails{}, tx)
		}
		return nil
	})

	if txErr != nil {
		var apiErr *TypedTxErr
		if errors.As(txErr, &apiErr) {
			c.JSON(apiErr.Status, gin.H{"code": apiErr.Code, "timestamp": extra.GetTime()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": api_errors.ServerError, "timestamp": extra.GetTime()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"voted": true, "timestamp": extra.GetTime()})
}
