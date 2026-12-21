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

// DELETE /moderation/organizations/:id/suspension {reason} (Admin)
func unsuspendOrganization(c *gin.Context) {
	var body guard.ReasonBody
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
		if err := db_helpers.UpdateByID(&tables.Organization{}, target.ID, guard.LiftUpdates(), tx); err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "organization_unsuspended", tables.AuditDetails{TargetOrganizationID: &target.ID, Reason: body.Reason})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
