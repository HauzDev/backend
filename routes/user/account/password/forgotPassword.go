package user_account_password

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

const actionForgotPassword = "account.forgot_password" // payload: forgotPasswordBody

type forgotPasswordBody struct {
	Email string `json:"email" binding:"required,email,max=255"`
}

// POST /v1/user/account/password/forgot
// Pede captcha como o login. A resposta é a mesma exista a conta ou não.
func forgotPassword(c *gin.Context) {
	var body forgotPasswordBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	body.Email = strings.ToLower(strings.TrimSpace(body.Email))
	shared.WithCaptcha(c, actionForgotPassword, body)
}

func init() {
	pending.Register(actionForgotPassword, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var body forgotPasswordBody
		if !shared.LoadPayload(c, raw, &body) {
			return
		}
		user, err := db_helpers.AccByEmail(body.Email, db.GetReadDB())
		if err == nil && user != nil && user.ID != 0 {
			// Em segundo plano, para o tempo de resposta não revelar quais e-mails têm conta.
			go shared.SendPasswordReset(user.ID, user.Email, user.Password)
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message_code": "CHECK_MAIL", "message": ""})
	})
}
