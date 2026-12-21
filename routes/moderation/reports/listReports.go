package moderation_reports_routes_group

import (
	"net/http"
	"strings"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// GET /moderation/reports?status=OPEN&page=0&limit=20
func listReports(c *gin.Context) {
	status := db_enums.ReportStatus(strings.ToUpper(c.DefaultQuery("status", string(db_enums.ReportStatusOpen))))
	page, limit := shared.Page(c)
	reports := []tables.Report{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleModerator); err != nil {
			return err
		}
		if err := func() (err error) { reports, err = db_helpers.ListReportsByStatus(status, page, limit, tx); return }(); err != nil {
			return err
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
	c.JSON(http.StatusOK, reports)
}
