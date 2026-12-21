package user_me_otp

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

type otpVerifyBody struct {
	ReqID string `json:"req_id" binding:"required"`
	// Exatamente um dos dois: o código do app autenticador ou um código de recuperação.
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
}

// POST /v1/user/me/otp/verify
// Conclui uma requisição que respondeu erro 3 (ou a confirmação de /otp/renew). Não exige login
// (a verificação do login acontece por aqui), exceto para pedidos criados por uma conta logada.
// A resposta é a da requisição original, que roda depois do commit desta transação.
func verifyOTP(c *gin.Context) {
	var body otpVerifyBody
	if err := c.ShouldBindJSON(&body); err != nil || (body.Code == "") == (body.RecoveryCode == "") {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	req, err := pending.Get(body.ReqID, pending.MethodOTP)
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}

	var taken *pending.Request
	err = db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		if req == nil || req.Action == "" || req.UserID == 0 || !shared.CheckSessionOwner(c, req, tx) {
			return shared.Err(http.StatusBadRequest, verifyInvalidReq)
		}
		user, err := db_helpers.GetUserByID(req.UserID, tx)
		if err != nil || user == nil {
			return shared.Err(http.StatusBadRequest, verifyInvalidReq)
		}
		useRecovery := body.RecoveryCode != ""
		// Código de recuperação só vale em poucas ações e nunca para confirmar um OTP novo.
		if useRecovery && (req.OTPSecret != nil || !pending.RecoveryAllowed(req.Action)) {
			return shared.Err(http.StatusBadRequest, verifyInvalidReq)
		}
		allowed, err := pending.OTPAttempt(user.ID)
		if err != nil {
			return err
		}
		if !allowed {
			return shared.Err(http.StatusTooManyRequests, api_errors.Ratelimited)
		}
		if useRecovery {
			if !user.OTPEnabled {
				return shared.Err(http.StatusBadRequest, verifyInvalidReq)
			}
			used, err := db_helpers.UseRecoveryCode(user, body.RecoveryCode, tx)
			if err != nil {
				return err
			}
			if !used {
				pending.Fail(body.ReqID)
				return shared.Err(http.StatusUnauthorized, verifyInvalidCode)
			}
			taken, err = pending.Take(body.ReqID)
			if err != nil || taken == nil {
				return shared.Err(http.StatusBadRequest, verifyInvalidReq)
			}
			return nil
		}
		var step int64
		if req.OTPSecret != nil {
			step = extra.TOTPValidate(*req.OTPSecret, body.Code, 0)
		} else if user.OTPEnabled && user.OTPSecret != nil {
			step = extra.TOTPValidate(*user.OTPSecret, body.Code, user.OTPLastStep)
		}
		if step == 0 {
			pending.Fail(body.ReqID)
			return shared.Err(http.StatusUnauthorized, verifyInvalidCode)
		}
		// Grava o passo usado; a condição impede usar o mesmo código duas vezes em paralelo.
		stepSaved, err := db_helpers.SetUserOTPLastStep(user.ID, step, tx)
		if err != nil {
			return err
		}
		if !stepSaved {
			pending.Fail(body.ReqID)
			return shared.Err(http.StatusUnauthorized, verifyInvalidCode)
		}
		taken, err = pending.Take(body.ReqID)
		if err != nil || taken == nil {
			return shared.Err(http.StatusBadRequest, verifyInvalidReq)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}

	pending.ClearOTPAttempts(taken.UserID)
	if taken.OTPSecret != nil {
		c.Set(otpConfirmedSecretKey, *taken.OTPSecret)
		c.Set(recoveryCodesKey, taken.RecoveryCodes)
		c.Set(recoverySeedKey, taken.RecoverySeed)
	}
	if !taken.Run(c, pending.Verified{Method: pending.MethodOTP, Recovery: body.RecoveryCode != ""}) {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
	}
}
