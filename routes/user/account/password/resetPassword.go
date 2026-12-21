package user_account_password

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

type resetPasswordBody struct {
	Token       string `json:"token" binding:"required,max=64"`
	NewPassword string `json:"new_password" binding:"required,max=1024"`
}

const actionResetPassword = "account.reset_password" // payload: resetPasswordPayload (hash argon2, não a senha)

type resetPasswordPayload struct {
	UserID uint64 `json:"user_id"`
	Token  string `json:"token"`
	Hash   string `json:"hash"`
}

// POST /v1/user/account/password/reset
// Confere o link e a senha nova; se a conta tiver OTP ou passkey, pede também o segundo fator (erro 3,
// aceita código de recuperação). Só então troca a senha, encerra as outras sessões e já abre uma sessão nova.
func resetPassword(c *gin.Context) {
	var body resetPasswordBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	invalid := shared.Err(http.StatusBadRequest, invalidResetToken)
	var user *tables.User
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		// O link só é consumido depois do segundo fator; senha fraca ou fator errado não o queimam.
		t, err := shared.PasswordReset(body.Token, false)
		if err != nil {
			return err
		}
		if t == nil {
			return invalid
		}
		user, err = db_helpers.GetUserByID(t.UserID, tx)
		if err != nil {
			return err
		}
		if user == nil || extra.Sha256(user.Password) != t.PasswordHash {
			return invalid
		}
		if !extra.PasswordGetEntropy(body.NewPassword, user.Email) {
			return shared.Err(http.StatusBadRequest, weakResetPassword)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	hash, err := extra.PasswordHash(body.NewPassword)
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	shared.WithSecondFactor(c, user, false, db.GetWriteDB(), actionResetPassword, resetPasswordPayload{UserID: user.ID, Token: body.Token, Hash: hash})
}

func init() {
	pending.AllowRecovery(actionResetPassword)
	pending.Register(actionResetPassword, func(c *gin.Context, raw json.RawMessage, v pending.Verified) {
		var p resetPasswordPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		invalid := shared.Err(http.StatusBadRequest, invalidResetToken)
		var token *string
		var email string
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			t, err := shared.PasswordReset(p.Token, true)
			if err != nil {
				return err
			}
			if t == nil || t.UserID != p.UserID {
				return invalid
			}
			user, err := db_helpers.GetUserByID(p.UserID, tx)
			if err != nil {
				return err
			}
			if user == nil || extra.Sha256(user.Password) != t.PasswordHash {
				return invalid
			}
			// Quem abriu o link controla o e-mail, então ele fica confirmado.
			if err := db_helpers.ResetUserPassword(user.ID, p.Hash, tx); err != nil {
				return err
			}
			// Conta banida ou sem convite troca a senha, mas não abre sessão.
			if code, err := db_helpers.LoginBlock(user.ID, tx); err != nil {
				return err
			} else if code != 0 {
				return nil
			}
			email = user.Email
			token, err = db_helpers.GenerateSessionWithPasskey(user, v.PasskeyID, tx, c)
			if err != nil || token == nil || *token == "" {
				return shared.Err(http.StatusInternalServerError, api_errors.ServerError)
			}
			return nil
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		if token == nil {
			c.JSON(http.StatusOK, gin.H{"success": true, "message_code": "PASSWORD_CHANGED", "message": ""})
			return
		}
		go shared.SendNewSessionNotice(email, c.Request.UserAgent(), c.ClientIP())
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie("token", *token, 3600*24*30, "/", "", extra.IsProduction, true)
		c.JSON(http.StatusCreated, gin.H{"success": true, "message_code": "PASSWORD_CHANGED", "message": ""})
	})
}
