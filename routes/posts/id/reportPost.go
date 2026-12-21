package post_id_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// POST /posts/:id/report {reason, details}
func reportPost(c *gin.Context) {
	postID, ok := shared.ParamID(c, "id", api_errors.InvalidPost)
	if !ok {
		return
	}
	body, ok := shared.BindReport(c)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, profile, err := shared.AuthProfile(c, tx)
		if err != nil {
			return err
		}
		post, err := db_helpers.GetPostByIDAndProfile(postID, profile, tx)
		if be := db_helpers.BlockedByAuthorErr(err); be != nil {
			return be
		}
		if err != nil || post == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidPost)
		}
		if post.ProfileID == profile.ID {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		return shared.CreateReport(&tables.Report{
			ReporterID: user.ID, TargetType: db_enums.ReportTargetPost, PostID: &post.ID, ProfileID: post.ProfileID,
			CommunityID: post.CommunityID, Reason: body.Reason, Details: body.Details,
		}, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
