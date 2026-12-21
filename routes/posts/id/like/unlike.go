package post_id_like_routes_group

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	db_tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"

	. "hauz.dev/api/db"
	. "hauz.dev/api/extra/errorz"
)

const (
	deleteLikeDidntVoted = 1001
)

// DELETE /posts/:id/like
func unlikePost(c *gin.Context) {
	var body extra.OptionalOrg
	if !shared.BindJSON(c, &body) {
		return
	}
	postid, err := extra.ConvStringToUint64(c.Param("id"))
	if err != nil || postid == 0 {
		c.JSON(404, gin.H{
			"code":      api_errors.InvalidPost,
			"timestamp": extra.GetTime(),
		})
		return
	}

	db := GetWriteDB()
	txErr := db.Transaction(func(tx *gorm.DB) error {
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
			if err != nil {
				return &TypedTxErr{Status: http.StatusNotFound, Code: api_errors.InvalidOrganization}
			}
			isorgmember, err := db_helpers.IsUserOrganizationMember(user, org, tx)
			if err != nil {
				return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
			}
			if !isorgmember {
				return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.Forbidden}
			}
			if !db_helpers.UserHaveOrganizationPerm(user, org, db_enums.OrganizationRolePermPostVote, tx) {
				return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.NoOrganizationPerm}
			}
			profile, err = db_helpers.GetProfileByOrganization(org, tx)
			if err != nil || profile == nil || profile.ID == 0 {
				return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
			}
		} else {
			profile, err = db_helpers.GetProfileByUser(user, tx)
			if err != nil {
				return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
			}
			if profile == nil || profile.ID == 0 {
				return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.NeedsProfile}
			}
		}

		post, err := db_helpers.GetPostByIDAndProfile(postid, profile, tx)
		if be := db_helpers.BlockedByAuthorErr(err); be != nil {
			return be
		}
		if err != nil {
			return &TypedTxErr{Status: http.StatusNotFound, Code: api_errors.InvalidPost}
		}
		if post == nil || post.ID == 0 {
			return &TypedTxErr{Status: http.StatusNotFound, Code: api_errors.InvalidPost}
		}
		existingLike, err := db_helpers.GetPostLikeByProfileAndPost(profile, post, tx)
		if err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}
		if existingLike == nil {
			return &TypedTxErr{Status: http.StatusBadRequest, Code: deleteLikeDidntVoted}
		}

		err = db_helpers.DeletePostLike(profile, post, tx)
		if err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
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
	c.JSON(http.StatusCreated, gin.H{"deleted": true})
}
