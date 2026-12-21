package moderation_organizations_id_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// PUT /moderation/organizations/:id/suspension {reason, duration_minutes} (Admin)
func suspendOrganization(c *gin.Context) {
	var body guard.SuspendBody
	if c.ShouldBindJSON(&body) != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin)
		if err != nil {
			return err
		}
		target, err := guard.OrganizationTarget(c, tx)
		if err != nil {
			return err
		}
		if err := db_helpers.UpdateByID(&tables.Organization{}, target.ID, guard.SuspendUpdates(body), tx); err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "organization_suspended", tables.AuditDetails{TargetOrganizationID: &target.ID, Reason: body.Reason, DurationMinutes: &body.Duration})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
