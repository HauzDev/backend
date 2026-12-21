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

const (
	actionOTPRenew  = "me.otp_renew"  // payload: shared.UserPayload
	actionOTPEnable = "me.otp_enable" // payload: shared.UserPayload; o novo segredo vai em Request.OTPSecret
)

// POST /v1/user/me/otp/renew
// Gera um novo segredo de OTP. O segredo só passa a valer depois de confirmado em /user/me/otp/verify
// com o req_id devolvido e um código gerado pelo novo segredo. Se a conta já tiver OTP ou passkey,
// primeiro pede verificação (erro 3).
type renewOTPBody struct {
	Password string `json:"password" binding:"required,max=1024"`
}

func renewOTP(c *gin.Context) {
	var body renewOTPBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	var authed *tables.User
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		if valid, err := extra.PasswordVerify(body.Password, user.Password); err != nil || !valid {
			return shared.Err(http.StatusUnauthorized, wrongPassword)
		}
		authed = user
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	shared.WithSecondFactor(c, authed, true, db.GetWriteDB(), actionOTPRenew, shared.UserPayload{UserID: authed.ID})
}

func init() {
	// Depois do segundo fator: gera o segredo e cria o pedido de confirmação.
	pending.Register(actionOTPRenew, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p shared.UserPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		var user *tables.User
		err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
			var err error
			user, err = db_helpers.GetUserByID(p.UserID, tx)
			if err != nil || user == nil {
				return shared.Err(http.StatusInternalServerError, api_errors.ServerError)
			}
			return nil
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		secret, err := extra.TOTPGenerateSecret()
		if err != nil {
			shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
			return
		}
		// Os códigos de recuperação nascem junto com o segredo, mas só são gravados e mostrados
		// depois da confirmação: a resposta do /otp/verify é que os traz.
		seed, codes, err := extra.RecoveryCodesGenerate()
		if err != nil {
			shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
			return
		}
		id, err := pending.Create(&pending.Request{
			UserID:         user.ID,
			RequireSession: true,
			Methods:        []pending.Method{pending.MethodOTP},
			OTPSecret:      &secret,
			RecoveryCodes:  codes,
			RecoverySeed:   seed,
			Action:         actionOTPEnable,
			Payload:        raw,
		})
		if err != nil {
			shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
			return
		}
		c.JSON(http.StatusOK, gin.H{"req_id": id, "secret": secret, "otpauth_url": extra.TOTPURL(secret, user.Email)})
	})

	// Só é executada por /otp/verify, que já confirmou um código do novo segredo.
	pending.Register(actionOTPEnable, func(c *gin.Context, raw json.RawMessage, v pending.Verified) {
		var p shared.UserPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		secret, ok := c.Get(otpConfirmedSecretKey)
		if !ok || v.Method != pending.MethodOTP {
			shared.Fail(c, http.StatusBadRequest, verifyInvalidReq)
			return
		}
		codes, _ := c.Get(recoveryCodesKey)
		seed, _ := c.Get(recoverySeedKey)
		list, okCodes := codes.([]string)
		seedStr, okSeed := seed.(string)
		if !okCodes || !okSeed || len(list) == 0 {
			shared.Fail(c, http.StatusBadRequest, verifyInvalidReq)
			return
		}
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			if err := db_helpers.UpdateUserFields(p.UserID, map[string]interface{}{"otp_secret": secret, "otp_enabled": true, "otp_last_step": 0}, tx); err != nil {
				return err
			}
			return db_helpers.ReplaceRecoveryCodes(p.UserID, seedStr, list, tx)
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		// Só agora, com o OTP ativo, a pessoa recebe os códigos de recuperação.
		c.JSON(http.StatusOK, gin.H{"success": true, "message_code": "OTP_ENABLED", "message": "", "recovery_codes": list})
	})
}
