package user_me_passkeys

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

type createPasskeyBody struct {
	Password   string          `json:"password"` // exigida na etapa 1
	ReqID      string          `json:"req_id"`
	Name       string          `json:"name"`
	Credential json.RawMessage `json:"credential"`
}

const actionPasskeyBegin = "me.passkey_begin" // payload: shared.UserPayload

// POST /v1/user/me/passkeys
// Etapa 1 (sem credential): responde { req_id, options } para navigator.credentials.create().
// Se a conta já tiver OTP ou passkey, antes pede verificação (erro 3).
// Etapa 2 ({ req_id, name, credential }): cadastra a passkey e responde 201.
func createPasskey(c *gin.Context) {
	var body createPasskeyBody
	if !shared.BindJSON(c, &body) {
		return
	}
	wa, err := db_helpers.WebAuthn()
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}

	// Etapa 1
	if len(body.Credential) == 0 {
		if body.Password == "" || len(body.Password) > 1024 {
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
				return shared.Err(http.StatusUnauthorized, passkeyWrongPassword)
			}
			count, err := db_helpers.CountUserPasskeys(user.ID, tx)
			if err != nil {
				return err
			}
			if count >= maxPasskeys {
				return shared.Err(http.StatusBadRequest, passkeyLimit)
			}
			authed = user
			return nil
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		shared.WithSecondFactor(c, authed, true, db.GetWriteDB(), actionPasskeyBegin, shared.UserPayload{UserID: authed.ID})
		return
	}

	// Etapa 2
	name := strings.TrimSpace(body.Name)
	if name == "" {
		name = "Passkey"
	}
	if len([]rune(name)) > 50 {
		shared.Fail(c, http.StatusBadRequest, passkeyInvalidName)
		return
	}
	req, err := pending.Get(body.ReqID, pending.MethodPasskeyRegister)
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	var session webauthn.SessionData
	if req != nil {
		if err := json.Unmarshal(req.WebAuthnSession, &session); err != nil {
			shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
			return
		}
	}
	parsed, parseErr := protocol.ParseCredentialCreationResponseBytes(body.Credential)

	var passkey *tables.Passkey
	err = db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		if req == nil || req.UserID != user.ID || !shared.CheckSessionOwner(c, req, tx) {
			log.Printf("passkey: cadastro recusado, pedido inválido (encontrado=%t)", req != nil)
			return shared.Err(http.StatusBadRequest, passkeyInvalidReq)
		}
		if parseErr != nil {
			logPasskeyRefusal("resposta inválida", parseErr)
			pending.Fail(body.ReqID)
			return shared.Err(http.StatusBadRequest, passkeyInvalidCred)
		}
		waUser, err := db_helpers.LoadWebAuthnUser(user, tx)
		if err != nil {
			return err
		}
		cred, err := wa.CreateCredential(waUser, session, parsed)
		if err != nil {
			logPasskeyRefusal("credencial recusada", err)
			pending.Fail(body.ReqID)
			return shared.Err(http.StatusBadRequest, passkeyInvalidCred)
		}
		if taken, err := pending.Take(body.ReqID); err != nil || taken == nil {
			log.Printf("passkey: cadastro recusado, pedido expirado ou já usado (erro: %v)", err)
			return shared.Err(http.StatusBadRequest, passkeyInvalidReq)
		}

		passkey, err = db_helpers.CreatePasskey(user, name, cred, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": passkey.ID, "name": passkey.Name, "created_at": passkey.CreatedAt, "last_used_at": nil})
}

// logPasskeyRefusal registra o motivo da recusa. A biblioteca deixa o detalhe técnico em DevInfo.
func logPasskeyRefusal(stage string, err error) {
	var protoErr *protocol.Error
	if errors.As(err, &protoErr) {
		log.Printf("passkey: %s: %s: %s (%s)", stage, protoErr.Type, protoErr.Details, protoErr.DevInfo)
		return
	}
	log.Printf("passkey: %s: %v", stage, err)
}

func init() {
	// Depois do segundo fator: gera as opções de cadastro e o pedido da etapa 2.
	pending.Register(actionPasskeyBegin, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p shared.UserPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		wa, err := db_helpers.WebAuthn()
		if err != nil {
			shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
			return
		}
		var waUser *db_helpers.WebAuthnUser
		err = db.GetReadDB().Transaction(func(tx *gorm.DB) error {
			user, err := db_helpers.GetUserByID(p.UserID, tx)
			if err != nil || user == nil {
				return shared.Err(http.StatusInternalServerError, api_errors.ServerError)
			}
			waUser, err = db_helpers.LoadWebAuthnUser(user, tx)
			return err
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		exclude := make([]protocol.CredentialDescriptor, 0)
		for _, cred := range waUser.WebAuthnCredentials() {
			exclude = append(exclude, cred.Descriptor())
		}
		creation, session, err := wa.BeginRegistration(waUser,
			webauthn.WithExclusions(exclude),
			webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired),
		)
		if err != nil {
			shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
			return
		}
		rawSession, err := json.Marshal(session)
		if err != nil {
			shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
			return
		}
		id, err := pending.Create(&pending.Request{UserID: p.UserID, RequireSession: true, Methods: []pending.Method{pending.MethodPasskeyRegister}, WebAuthnSession: rawSession})
		if err != nil {
			shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
			return
		}
		c.JSON(http.StatusOK, gin.H{"req_id": id, "options": creation})
	})
}
