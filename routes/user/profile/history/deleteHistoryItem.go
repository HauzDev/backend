package user_profile_history

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// DELETE /user/profile/history/:post_id[?organization_id=]: tira uma postagem do histórico.
func deleteHistoryItem(c *gin.Context) {
	postID, ok := shared.ParamID(c, "post_id", api_errors.InvalidPost)
	if !ok {
		return
	}
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		profile, err := shared.ActingProfile(c, orgID, tx)
		if err != nil {
			return err
		}
		return db_helpers.DeleteProfileHistory(profile.ID, postID, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
