package user_me

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// DELETE /user/me/interests: apaga tudo o que foi registrado.
func clearInterests(c *gin.Context) {
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		_, profile, err := shared.AuthProfile(c, tx)
		if err != nil {
			return err
		}
		if err := db_helpers.ClearTelemetry(profile.ID, tx); err != nil {
			return err
		}
		return db_helpers.ClearInterests(profile.ID, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
