package user_me

import (
	"encoding/json"
	"net/http"
	"strings"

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

type emailBody struct {
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,max=1024"`
}

const actionEmail = "me.email" // payload: emailPayload

type emailPayload struct {
	UserID uint64 `json:"user_id"`
	Email  string `json:"email"`
}

// PATCH /v1/user/me/email
// Confere a senha e pede o segundo fator (erro 3) se a conta tiver; a troca acontece em actionEmail.
func patchEmail(c *gin.Context) {
	var body emailBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	email := strings.ToLower(strings.TrimSpace(body.Email))

	var authed *tables.User
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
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
		if email != user.Email && db_helpers.EmailUsed(email, tx) {
			return shared.Err(http.StatusConflict, emailInUse)
		}
		authed = user
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	shared.WithSecondFactor(c, authed, true, db.GetWriteDB(), actionEmail, emailPayload{UserID: authed.ID, Email: email})
}

func init() {
	pending.Register(actionEmail, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p emailPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		changed, oldEmail := false, ""
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			user, err := db_helpers.GetUserByID(p.UserID, tx)
			if err != nil || user == nil {
				return shared.Err(http.StatusInternalServerError, api_errors.ServerError)
			}
			if p.Email != user.Email && db_helpers.EmailUsed(p.Email, tx) {
				return shared.Err(http.StatusConflict, emailInUse)
			}
			updates := map[string]interface{}{"email": p.Email}
			// O endereço novo ainda não foi confirmado.
			if p.Email != user.Email {
				updates["email_verified"] = false
				changed, oldEmail = true, user.Email
			}
			return db_helpers.UpdateUserFields(user.ID, updates, tx)
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		if changed {
			shared.SendEmailChangedNotice(oldEmail, p.Email)
			shared.SendEmailVerification(p.UserID, p.Email)
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message_code": "EMAIL_CHANGED", "message": "", "email": p.Email})
	})
}
