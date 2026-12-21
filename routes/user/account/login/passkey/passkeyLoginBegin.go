package user_account_login_passkey

import (
	"encoding/json"
	"net/http"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/gin-gonic/gin"

	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

// POST /v1/user/account/login/passkey/begin
// Responde as opções para navigator.credentials.get() e um req_id. Não usa o banco.
func passkeyLoginBegin(c *gin.Context) {
	wa, err := db_helpers.WebAuthn()
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	assertion, session, err := wa.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	raw, err := json.Marshal(session)
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	id, err := pending.Create(&pending.Request{Methods: []pending.Method{pending.MethodPasskey}, WebAuthnSession: raw})
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	c.JSON(http.StatusOK, gin.H{"req_id": id, "options": assertion})
}
