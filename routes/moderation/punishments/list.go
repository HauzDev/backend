package moderation_punishments_routes_group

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

// GET /moderation/punishments?active=true&type=BAN&page=0 (Moderador): punições de toda a plataforma.
func list(c *gin.Context) {
	page, limit := shared.Page(c)
	out := []map[string]any{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleModerator); err != nil {
			return err
		}
		var err error
		out, err = db_helpers.ListPunishmentRows(c.Query("active") == "true", c.Query("type"), page, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
