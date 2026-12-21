package moderation_apps_id_routes_group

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

// PUT /moderation/apps/:id/verification {reason} (Admin): selo "App verificado" e teto de 130 comunidades.
func grantAppVerification(c *gin.Context) {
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
		app, err := guard.AppTarget(c, tx)
		if err != nil {
			return err
		}
		if err := db_helpers.SetAppVerified(app, true, tx); err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "verification_changed", tables.AuditDetails{TargetProfileID: &app.ProfileID, TargetUsername: app.Profile.Username, Verification: string(db_enums.VerificationApp), Reason: body.Reason})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
