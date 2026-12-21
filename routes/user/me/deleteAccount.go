package user_me

import (
	"encoding/json"
	"errors"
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
	ownsCommunities   = 1002 // Apague suas comunidades antes
	ownsOrganizations = 1003 // Apague as organizações em que você é o único dono antes
)

const actionDeleteAccount = "me.delete" // payload: shared.UserPayload

// DELETE /user/me {password}
// Pede o segundo fator, se houver. Contas suspensas ou banidas não têm sessão e não podem ser apagadas.
func deleteAccount(c *gin.Context) {
	var body struct {
		Password string `json:"password" binding:"required,max=1024"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	var authed *tables.User
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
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
	shared.WithSecondFactor(c, authed, true, db.GetWriteDB(), actionDeleteAccount, shared.UserPayload{UserID: authed.ID})
}

func init() {
	pending.Register(actionDeleteAccount, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p shared.UserPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			err := db_helpers.DeleteAccount(p.UserID, tx)
			switch {
			case errors.Is(err, db_helpers.ErrAccountBanned):
				return shared.Err(http.StatusForbidden, api_errors.AccountBanned)
			case errors.Is(err, db_helpers.ErrOwnsCommunities):
				return shared.Err(http.StatusConflict, ownsCommunities)
			case errors.Is(err, db_helpers.ErrOwnsOrganizations):
				return shared.Err(http.StatusConflict, ownsOrganizations)
			}
			return err
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie("token", "", -1, "/", "", extra.IsProduction, true)
		c.JSON(http.StatusOK, gin.H{"success": true, "message_code": "ACCOUNT_DELETED", "message": ""})
	})
}
