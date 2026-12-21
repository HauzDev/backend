package user_me_otp

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /v1/user/me/otp/recovery-codes
// Quantos códigos de recuperação ainda valem (os códigos em si nunca voltam a ser mostrados).
func recoveryCodesStatus(c *gin.Context) {
	var remaining int64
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
		remaining, err = db_helpers.CountUnusedRecoveryCodes(user.ID, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"remaining": remaining, "total": extra.RecoveryCodeCount})
}
