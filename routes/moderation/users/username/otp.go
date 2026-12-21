package moderation_users_username_routes_group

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

// DELETE /moderation/users/:username/otp {reason} (Admin): desliga o 2FA de quem perdeu o acesso.
func otp(c *gin.Context) {
	var body guard.ReasonBody
	_ = c.ShouldBindJSON(&body)
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin)
		if err != nil {
			return err
		}
		target, profile, err := guard.TargetUser(actor, c.Param("username"), tx)
		if err != nil {
			return err
		}
		if !target.OTPEnabled {
			return shared.Err(http.StatusConflict, guard.InvalidState)
		}
		if err := db_helpers.ResetUserOTP(target.ID, tx); err != nil {
			return err
		}
		if err := db_helpers.DeleteUserSessions(target.ID, tx); err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "user_otp_reset", tables.AuditDetails{TargetUserID: &target.ID, TargetUsername: profile.Username, Reason: body.Reason})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
