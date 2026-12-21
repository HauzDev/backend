package user_me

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

type passwordBody struct {
	CurrentPassword string `json:"current_password" binding:"required,max=1024"`
	NewPassword     string `json:"new_password" binding:"required,max=1024"`
}

const actionPassword = "me.password" // payload: passwordPayload (hash argon2, não a senha)

type passwordPayload struct {
	UserID uint64 `json:"user_id"`
	Hash   string `json:"hash"`
}

// PATCH /v1/user/me/password
// Ao trocar a senha, todas as outras sessões são encerradas (em actionPassword, depois do segundo fator).
func patchPassword(c *gin.Context) {
	var body passwordBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var authed *tables.User
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		if valid, err := extra.PasswordVerify(body.CurrentPassword, user.Password); err != nil || !valid {
			return shared.Err(http.StatusUnauthorized, wrongPassword)
		}
		if !extra.PasswordGetEntropy(body.NewPassword, user.Email) {
			return shared.Err(http.StatusBadRequest, weakPassword)
		}
		authed = user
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
	shared.WithSecondFactor(c, authed, true, db.GetWriteDB(), actionPassword, passwordPayload{UserID: authed.ID, Hash: hash})
}

func init() {
	pending.Register(actionPassword, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p passwordPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		var currentID uint64
		if session, _ := extra.SessionByCtx(c); session != nil {
			currentID = session.Id
		}
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			return db_helpers.SetUserPasswordAndDropOtherSessions(p.UserID, p.Hash, currentID, tx)
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message_code": "PASSWORD_CHANGED", "message": ""})
	})
}
