package post_id_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// POST /posts/:id/seen
func markSeen(c *gin.Context) {
	postID, ok := shared.ParamID(c, "id", api_errors.InvalidPost)
	if !ok {
		return
	}
	var body extra.OptionalOrg
	if !shared.BindJSON(c, &body) {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		profile, err := shared.ActingProfile(c, body.OrganizationID, tx)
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
		return db_helpers.MarkPostsSeen(profile.ID, []uint64{postID}, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
