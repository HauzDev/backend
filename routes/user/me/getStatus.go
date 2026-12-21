package user_me

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// GET /user/me/status: o status escolhido.
func getStatus(c *gin.Context) {
	var status string
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		_, profile, err := shared.AuthProfile(c, tx)
		if err != nil {
			return err
		}
		status, err = db_helpers.GetPresenceChoice(profile.ID, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": status})
}
