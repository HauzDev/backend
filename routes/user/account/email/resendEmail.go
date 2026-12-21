package user_account_email

import (
	"encoding/json"
	"net/http"
	"strings"

	user_account_common "hauz.dev/api/routes/user/account/common"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

const (
	resendInvalidCredentials = 1001
	resendAlreadyVerified    = 1002
	resendTooSoon            = 1003 // um reenvio por minuto
)

const actionResendEmail = "account.resend_email" // payload: resendEmailBody (cifrado no Redis)

type resendEmailBody struct {
	Email    string `json:"email" binding:"required,max=255"`
	Password string `json:"password" binding:"required,max=1024"`
}

// POST /v1/user/account/email/resend
// Reenvia o link de confirmação. Sempre pede captcha (erro 2, se configurado) e exige a senha.
func resendEmail(c *gin.Context) {
	var body resendEmailBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	body.Email = strings.ToLower(strings.TrimSpace(body.Email))
	shared.WithCaptcha(c, actionResendEmail, body)
}

func init() {
	pending.Register(actionResendEmail, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var body resendEmailBody
		if !shared.LoadPayload(c, raw, &body) {
			return
		}
		user, err := db_helpers.AccByEmail(body.Email, db.GetReadDB())
		if err != nil || user == nil || user.ID == 0 {
			_, _ = extra.PasswordVerify(body.Password, user_account_common.DummyHash())
			shared.Fail(c, http.StatusUnauthorized, resendInvalidCredentials)
			return
		}
		if ok, err := extra.PasswordVerify(body.Password, user.Password); !ok || err != nil {
			shared.Fail(c, http.StatusUnauthorized, resendInvalidCredentials)
			return
		}
		if user.EmailVerified || !extra.EmailVerificationRequired() {
			shared.Fail(c, http.StatusConflict, resendAlreadyVerified)
			return
		}
		sent, err := shared.ResendEmailVerification(user.ID, user.Email)
		if err != nil {
			shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
			return
		}
		if !sent {
			shared.Fail(c, http.StatusConflict, resendTooSoon)
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message_code": "CHECK_MAIL", "message": ""})
	})
}
