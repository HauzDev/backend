package user_account_login_passkey

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

const (
	passkeyLoginInvalidReq  = 1001 // req_id inválido, expirado ou já usado
	passkeyLoginInvalidCred = 1002 // credencial inválida ou passkey não cadastrada
)

type passkeyFinishBody struct {
	ReqID      string          `json:"req_id" binding:"required"`
	Credential json.RawMessage `json:"credential" binding:"required"`
}

// POST /v1/user/account/login/passkey/finish
func passkeyLoginFinish(c *gin.Context) {
	var body passkeyFinishBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	req, err := pending.Get(body.ReqID, pending.MethodPasskey)
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	if req == nil || req.Action != "" || req.UserID != 0 {
		// Só aceita pedidos criados por /login/passkey/begin.
		shared.Fail(c, http.StatusBadRequest, passkeyLoginInvalidReq)
		return
	}
	wa, err := db_helpers.WebAuthn()
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	var session webauthn.SessionData
	if err := json.Unmarshal(req.WebAuthnSession, &session); err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(body.Credential)
	if err != nil {
		pending.Fail(body.ReqID)
		shared.Fail(c, http.StatusBadRequest, passkeyLoginInvalidCred)
		return
	}

	var token *string
	var email string
	err = db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		var waUser *db_helpers.WebAuthnUser
		handler := func(rawID, userHandle []byte) (webauthn.User, error) {
			if len(userHandle) != 8 {
				return nil, errors.New("user handle inválido")
			}
			user, err := db_helpers.GetUserByID(binary.BigEndian.Uint64(userHandle), tx)
			if err != nil || user == nil {
				return nil, errors.New("usuário não encontrado")
			}
			waUser, err = db_helpers.LoadWebAuthnUser(user, tx)
			if err != nil {
				return nil, err
			}
			return waUser, nil
		}
		_, cred, err := wa.ValidatePasskeyLogin(handler, session, parsed)
		if err != nil || waUser == nil || cred == nil {
			pending.Fail(body.ReqID)
			return shared.Err(http.StatusUnauthorized, passkeyLoginInvalidCred)
		}
		passkey := waUser.PasskeyByCredentialID(cred.ID)
		if passkey == nil {
			return shared.Err(http.StatusUnauthorized, passkeyLoginInvalidCred)
		}
		if taken, err := pending.Take(body.ReqID); err != nil || taken == nil {
			return shared.Err(http.StatusBadRequest, passkeyLoginInvalidReq)
		}

		if code, err := db_helpers.LoginBlock(waUser.User.ID, tx); err != nil {
			return err
		} else if code != 0 {
			return shared.Err(http.StatusForbidden, code)
		}
		if err := db_helpers.SavePasskeyUse(passkey, cred, tx); err != nil {
			return err
		}
		email = waUser.User.Email
		token, err = db_helpers.GenerateSessionWithPasskey(waUser.User, &passkey.ID, tx, c)
		if err != nil || token == nil || *token == "" {
			return shared.Err(http.StatusInternalServerError, api_errors.ServerError)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	go shared.SendNewSessionNotice(email, c.Request.UserAgent(), c.ClientIP())
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("token", *token, 3600*24*30, "/", "", extra.IsProduction, true)
	c.JSON(http.StatusCreated, gin.H{"success": true, "message_code": "LOGGED_IN", "message": ""})
}
