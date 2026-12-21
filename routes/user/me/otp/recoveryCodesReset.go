package user_me_otp

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

const actionRecoveryReset = "me.otp_recovery_reset" // payload: shared.UserPayload

// POST /v1/user/me/otp/recovery-codes
// Gera uma lista nova de códigos de recuperação e invalida a anterior. Pede o erro 3: aceita o OTP ou um
// código da lista atual (via /otp/verify com recovery_code). Responde { "recovery_codes": [...] }.
func resetRecoveryCodes(c *gin.Context) {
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
	shared.WithSecondFactor(c, authed, true, db.GetWriteDB(), actionRecoveryReset, shared.UserPayload{UserID: authed.ID})
}

func init() {
	pending.AllowRecovery(actionRecoveryReset)
	pending.Register(actionRecoveryReset, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p shared.UserPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		seed, codes, err := extra.RecoveryCodesGenerate()
		if err != nil {
			shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
			return
		}
		err = db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			user, err := db_helpers.GetUserByID(p.UserID, tx)
			if err != nil || user == nil || !user.OTPEnabled {
				return shared.Err(http.StatusBadRequest, otpNotEnabled)
			}
			return db_helpers.ReplaceRecoveryCodes(p.UserID, seed, codes, tx)
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message_code": "RECOVERY_CODES_RESET", "message": "", "recovery_codes": codes})
	})
}
