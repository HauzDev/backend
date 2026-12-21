package shared

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
)

func run(c *gin.Context, action string, payload json.RawMessage, v pending.Verified) {
	if !pending.Dispatch(c, action, payload, v) {
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
	}
}

// WithCaptcha executa a ação direto se o Turnstile estiver desativado; senão guarda a ação no Redis e
// responde o erro 2 com req_id. A ação roda em POST /captcha/verify.
func WithCaptcha(c *gin.Context, action string, data interface{}) {
	payload, err := pending.NewPayload(data)
	if err != nil {
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	if !extra.CaptchaEnabled() {
		run(c, action, payload, pending.Verified{})
		return
	}
	id, err := pending.Create(&pending.Request{Methods: []pending.Method{pending.MethodCaptcha}, Action: action, Payload: payload})
	if err != nil {
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	c.JSON(http.StatusForbidden, gin.H{"code": api_errors.NeedsCaptcha, "req_id": id, "timestamp": extra.GetTime()})
}

// WithSecondFactor executa a ação direto se o usuário não tiver OTP nem passkeys; senão guarda a ação e
// responde o erro 3 com req_id, options e, se houver passkey, passkey_options (para navigator.credentials.get).
// requireSession indica se a verificação precisa ser feita pela mesma conta logada.
func WithSecondFactor(c *gin.Context, user *_db.User, requireSession bool, db *gorm.DB, action string, data interface{}) {
	payload, err := pending.NewPayload(data)
	if err != nil {
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	// Lê os fatores (e, se houver passkey, as credenciais) numa transação.
	var factors []string
	var waUser *db_helpers.WebAuthnUser
	err = db.Transaction(func(tx *gorm.DB) error {
		var err error
		factors, err = db_helpers.UserSecondFactors(user, tx)
		if err != nil {
			return err
		}
		for _, f := range factors {
			if f == "passkey" {
				waUser, err = db_helpers.LoadWebAuthnUser(user, tx)
				return err
			}
		}
		return nil
	})
	if err != nil {
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	if len(factors) == 0 {
		run(c, action, payload, pending.Verified{})
		return
	}
	req := &pending.Request{UserID: user.ID, RequireSession: requireSession, Action: action, Payload: payload}
	resp := gin.H{"code": api_errors.NeedsOTP, "timestamp": extra.GetTime()}
	for _, f := range factors {
		switch f {
		case "otp":
			req.Methods = append(req.Methods, pending.MethodOTP)
		case "passkey":
			wa, err := db_helpers.WebAuthn()
			if err != nil {
				continue
			}
			assertion, session, err := wa.BeginLogin(waUser)
			if err != nil {
				continue
			}
			raw, err := json.Marshal(session)
			if err != nil {
				continue
			}
			req.Methods = append(req.Methods, pending.MethodPasskey)
			req.WebAuthnSession = raw
			resp["passkey_options"] = assertion
		}
	}
	if len(req.Methods) == 0 {
		// Só há passkey e o WebAuthn não está configurado: não é seguro pular a verificação.
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	resp["options"] = req.Methods
	id, err := pending.Create(req)
	if err != nil {
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	resp["req_id"] = id
	c.JSON(http.StatusForbidden, resp)
}

// CheckSessionOwner valida, para pedidos com RequireSession, que quem verifica é a mesma conta.
func CheckSessionOwner(c *gin.Context, req *pending.Request, db *gorm.DB) bool {
	if !req.RequireSession {
		return true
	}
	user, err := db_helpers.GetAuthedUserFromContext(c, db)
	return err == nil && user != nil && user.ID == req.UserID
}

// UserPayload é o payload das ações que só precisam do ID do usuário.
type UserPayload struct {
	UserID uint64 `json:"user_id"`
}

// LoadPayload decodifica o payload; responde erro 6 se falhar.
func LoadPayload(c *gin.Context, raw json.RawMessage, v interface{}) bool {
	if err := json.Unmarshal(raw, v); err != nil {
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return false
	}
	return true
}

// WithPasskeyOnly é como WithSecondFactor, mas aceita só passkey (OTP não vale). Se a conta não tiver passkey,
// responde noPasskeyCode com 403.
func WithPasskeyOnly(c *gin.Context, user *_db.User, requireSession bool, db *gorm.DB, action string, noPasskeyCode int, data interface{}) {
	payload, err := pending.NewPayload(data)
	if err != nil {
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	var waUser *db_helpers.WebAuthnUser
	var count int64
	err = db.Transaction(func(tx *gorm.DB) error {
		var err error
		count, err = db_helpers.CountUserPasskeys(user.ID, tx)
		if err != nil || count == 0 {
			return err
		}
		waUser, err = db_helpers.LoadWebAuthnUser(user, tx)
		return err
	})
	if err != nil {
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	if count == 0 {
		Fail(c, http.StatusForbidden, noPasskeyCode)
		return
	}
	wa, err := db_helpers.WebAuthn()
	if err != nil {
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	assertion, session, err := wa.BeginLogin(waUser)
	if err != nil {
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	raw, err := json.Marshal(session)
	if err != nil {
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	id, err := pending.Create(&pending.Request{UserID: user.ID, RequireSession: requireSession, Methods: []pending.Method{pending.MethodPasskey}, WebAuthnSession: raw, Action: action, Payload: payload})
	if err != nil {
		Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	c.JSON(http.StatusForbidden, gin.H{"code": api_errors.NeedsOTP, "req_id": id, "options": []pending.Method{pending.MethodPasskey}, "passkey_options": assertion, "timestamp": extra.GetTime()})
}
