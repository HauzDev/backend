package moderation_routes_group

import (
	"net/http"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// GET /moderation/stats (Admin): números gerais da plataforma.
func stats(c *gin.Context) {
	out := gin.H{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin); err != nil {
			return err
		}
		n, err := db_helpers.PlatformStats(tx)
		if err != nil {
			return err
		}
		for k, v := range n {
			out[k] = v
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
