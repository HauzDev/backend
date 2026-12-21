package user_me_otp

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

const actionOTPDisable = "me.otp_disable" // payload: shared.UserPayload

// DELETE /v1/user/me/otp
func disableOTP(c *gin.Context) {
	var authed *tables.User
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		if !user.OTPEnabled {
			return shared.Err(http.StatusBadRequest, otpNotEnabled)
		}
		authed = user
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	shared.WithSecondFactor(c, authed, true, db.GetWriteDB(), actionOTPDisable, shared.UserPayload{UserID: authed.ID})
}

func init() {
	pending.AllowRecovery(actionOTPDisable)
	pending.Register(actionOTPDisable, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p shared.UserPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			return db_helpers.ResetUserOTP(p.UserID, tx)
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message_code": "OTP_DISABLED", "message": ""})
	})
}
