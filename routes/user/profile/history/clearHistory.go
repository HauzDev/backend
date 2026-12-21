package user_profile_history

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// DELETE /user/profile/history[?organization_id=]: apaga todo o histórico de postagens vistas.
func clearHistory(c *gin.Context) {
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		profile, err := shared.ActingProfile(c, orgID, tx)
		if err != nil {
			return err
		}
		// postID 0: o histórico inteiro.
		return db_helpers.DeleteProfileHistory(profile.ID, 0, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
