package post_id_routes_group

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"

	. "hauz.dev/api/db"
	. "hauz.dev/api/extra/errorz"
)

var (
	deletePostNotFoundCode = 1001
)

// DELETE /posts/[id]
func deletePostById(c *gin.Context) {
	var postID = c.Param("id")
	postIDn, err := extra.ConvStringToUint64(postID)
	if err != nil || postIDn == 0 {
		c.JSON(404, gin.H{
			"code":      api_errors.InvalidPost,
			"timestamp": extra.GetTime(),
		})
		return
	}
	var body extra.OptionalOrg
	if !shared.BindJSON(c, &body) {
		return
	}
	if queryOrg, ok := shared.QueryOrgID(c); !ok {
		return
	} else if queryOrg != nil {
		body.OrganizationID = queryOrg
	}
	var db = GetWriteDB()

	txErr := db.Transaction(func(tx *gorm.DB) error {
		var user, err = db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}
		if user == nil || user.ID == 0 {
			return &TypedTxErr{Status: http.StatusUnauthorized, Code: api_errors.NeedsLogin}
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}
		profile := actor.Profile

		post, err := db_helpers.GetPostByIDAndProfile(postIDn, profile, tx)
		if be := db_helpers.BlockedByAuthorErr(err); be != nil {
			return be
		}
		if err != nil || post == nil {
			return &TypedTxErr{Status: http.StatusNotFound, Code: deletePostNotFoundCode}
		}
		if post.Type == db_enums.PostTypeEvent && post.CommunityID != nil {
			// Evento de comunidade: apaga quem tem "Gerenciar eventos", sendo autor ou não.
			if post.Community == nil || !db_helpers.ProfileHasCommunityPermission(profile, post.Community, db_enums.CommunityPermManageEvents, tx) {
				return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.NoCommunityPerm}
			}
			restricted, err := db_helpers.ProfileRestrictedInCommunity(*post.CommunityID, profile.ID, tx)
			if err != nil {
				return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
			}
			if restricted {
				return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.NoCommunityPerm}
			}
		} else if post.ProfileID != profile.ID {
			return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.Forbidden}
		} else if actor.Organization != nil {
			// A própria postagem pede "Postar"; a de outro membro, "Apagar postagens de outros".
			permission := db_enums.OrganizationRolePermPostDelete
			if post.OrgUserID != nil && *post.OrgUserID == user.ID {
				permission = db_enums.OrganizationRolePermPost
			}
			if !db_helpers.UserHaveOrganizationPerm(user, actor.Organization, permission, tx) {
				return &TypedTxErr{Status: http.StatusForbidden, Code: api_errors.NoOrganizationPerm}
			}
		}

		post.Deleted = true
		now := time.Now()
		post.DeletedAt = &now
		if err := db_helpers.SavePost(post, tx); err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}
		if post.CommunityID != nil && post.ProfileID != profile.ID {
			return db_helpers.CommunityAudit(tx, *post.CommunityID, user.ID, db_enums.CommunityAuditEventDeleted, tables.AuditDetails{PostID: &post.ID, TargetProfileID: &post.ProfileID})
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
	c.JSON(http.StatusOK, &gin.H{"deleted": true})
}
