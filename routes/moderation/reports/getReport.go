package moderation_reports_routes_group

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

// GET /moderation/reports/:id
func getReport(c *gin.Context) {
	id, ok := shared.ParamID(c, "id", guard.TargetNotFound)
	if !ok {
		return
	}
	reports := []tables.Report{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleModerator); err != nil {
			return err
		}
		var err error
		if reports, err = db_helpers.GetReportsByID(id, tx); err != nil {
			return err
		}
		if len(reports) == 0 {
			return shared.Err(http.StatusNotFound, guard.TargetNotFound)
		}
		if err := shared.LoadReportAuthors(reports, tx); err != nil {
			return err
		}
		return shared.LoadReportTargets(reports, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, reports[0])
}
