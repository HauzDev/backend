package user_me_passkey

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

const (
	verifyInvalidReq  = 1001 // req_id inválido, expirado, já usado ou de outra conta
	verifyInvalidCode = 1002 // Credencial incorreta (após 5 erros o req_id é descartado)
)

type passkeyVerifyBody struct {
	ReqID      string          `json:"req_id" binding:"required"`
	Credential json.RawMessage `json:"credential" binding:"required"`
}

// POST /v1/user/me/passkey/verify
// Conclui uma requisição que respondeu erro 3 usando a passkey (passkey_options do erro).
// A resposta é a da requisição original, que roda depois do commit desta transação.
func verifyPasskey(c *gin.Context) {
	var body passkeyVerifyBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	req, err := pending.Get(body.ReqID, pending.MethodPasskey)
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	wa, err := db_helpers.WebAuthn()
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}

	var taken *pending.Request
	var passkeyID uint64
	err = db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		if req == nil || req.Action == "" || req.UserID == 0 || !shared.CheckSessionOwner(c, req, tx) {
			return shared.Err(http.StatusBadRequest, verifyInvalidReq)
		}
		user, err := db_helpers.GetUserByID(req.UserID, tx)
		if err != nil || user == nil {
			return shared.Err(http.StatusBadRequest, verifyInvalidReq)
		}
		waUser, err := db_helpers.LoadWebAuthnUser(user, tx)
		if err != nil {
			return err
		}
		var session webauthn.SessionData
		if err := json.Unmarshal(req.WebAuthnSession, &session); err != nil {
			return err
		}
		parsed, err := protocol.ParseCredentialRequestResponseBytes(body.Credential)
		if err != nil {
			pending.Fail(body.ReqID)
			return shared.Err(http.StatusBadRequest, verifyInvalidCode)
		}
		cred, err := wa.ValidateLogin(waUser, session, parsed)
		if err != nil || cred == nil {
			pending.Fail(body.ReqID)
			return shared.Err(http.StatusUnauthorized, verifyInvalidCode)
		}
		passkey := waUser.PasskeyByCredentialID(cred.ID)
		if passkey == nil {
			return shared.Err(http.StatusUnauthorized, verifyInvalidCode)
		}
		taken, err = pending.Take(body.ReqID)
		if err != nil || taken == nil {
			return shared.Err(http.StatusBadRequest, verifyInvalidReq)
		}
		passkeyID = passkey.ID
		return db_helpers.SavePasskeyUse(passkey, cred, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}

	if !taken.Run(c, pending.Verified{Method: pending.MethodPasskey, PasskeyID: &passkeyID}) {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
	}
}
