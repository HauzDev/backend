package moderation_reports_routes_group

import (
	"net/http"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// PATCH /moderation/reports/:id {status: RESOLVED|DISMISSED, note}
func handleReport(c *gin.Context) {
	id, ok := shared.ParamID(c, "id", guard.TargetNotFound)
	if !ok {
		return
	}
	var body shared.HandleReportBody
	if c.ShouldBindJSON(&body) != nil || !body.Valid() {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := guard.RequireStaff(c, tx, db_enums.UserRoleModerator)
		if err != nil {
			return err
		}
		affected, err := db_helpers.HandleReport(id, user.ID, body.Status, body.Note, tx)
		if err != nil {
			return err
		}
		if affected == 0 {
			return shared.Err(http.StatusNotFound, guard.InvalidState)
		}
		return guard.Audit(tx, user.ID, "report_handled", tables.AuditDetails{ReportID: &id, Status: string(body.Status)})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
