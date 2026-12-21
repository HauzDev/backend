package user_me

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// PUT /user/me/status {status: available|dnd|afk|offline}
func putStatus(c *gin.Context) {
	var body struct {
		Status string `json:"status" binding:"required,oneof=available dnd afk offline"`
	}
	if !shared.BindJSON(c, &body) {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		_, profile, err := shared.AuthProfile(c, tx)
		if err != nil {
			return err
		}
		return db_helpers.SetPresenceStatus(profile.ID, body.Status, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
