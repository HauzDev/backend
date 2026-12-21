package moderation_routes_group

import (
	"net/http"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// GET /moderation/audit-logs?page=0&limit=50
func listAuditLogs(c *gin.Context) {
	page, limit := shared.Page(c)
	logs := []tables.PlatformAuditLog{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleModerator); err != nil {
			return err
		}
		var err error
		logs, err = db_helpers.ListPlatformAuditLogs(c.Query("action"), c.Query("author_id"), page, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, logs)
}
