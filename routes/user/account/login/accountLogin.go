package user_account_login

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	user_account_common "hauz.dev/api/routes/user/account/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	. "hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	. "hauz.dev/api/extra/errorz"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

const (
	invalidEmailPass  = 1001
	needVerifiedEmail = 1002
	needsInvite       = 1003
	_invalidInvite    = 1004
)

type login_req struct {
	Email      string `json:"email" binding:"required"`
	Password   string `json:"password" binding:"required"`
	InviteCode string `json:"invite_code"`
}

// POST /v1/user/account/login
// Pode pedir captcha (erro 2, se TURNSTILE_SECRET_KEY estiver configurado) e, depois da senha,
// verificação em duas etapas (erro 3, se a conta tiver OTP ou passkey).
func accountLogin(c *gin.Context) {
	var body login_req
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": api_errors.MissingArgs, "timestamp": extra.GetTime()})
		return
	}
	body.Email = strings.ToLower(strings.TrimSpace(body.Email))
	shared.WithCaptcha(c, actionLogin, body)
}

const (
	actionLogin = "account.login" // payload: login_req (cifrado no Redis)
)

func init() {
	pending.AllowRecovery(user_account_common.ActionFinishLogin)

	// Continuação do login depois do captcha: confere senha, e-mail e convite e pede o segundo fator.
	pending.Register(actionLogin, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var body login_req
		if !shared.LoadPayload(c, raw, &body) {
			return
		}

		var loggedUser, unverified *_db.User
		err := GetWriteDB().Transaction(func(tx *gorm.DB) error {
			user, err := db_helpers.AccByEmail(body.Email, tx)
			if user == nil || user.ID == 0 || err != nil {
				// Mesmo custo de uma senha errada, para o tempo não revelar quais e-mails existem.
				_, _ = extra.PasswordVerify(body.Password, user_account_common.DummyHash())
				return &TypedTxErr{Status: http.StatusUnauthorized, Code: invalidEmailPass}
			}
			if val, err := extra.PasswordVerify(body.Password, user.Password); !val || err != nil {
				return &TypedTxErr{Status: http.StatusUnauthorized, Code: invalidEmailPass}
			}
			if !user.EmailVerified && extra.EmailVerificationRequired() {
				unverified = user
				return &TypedTxErr{Status: http.StatusUnauthorized, Code: needVerifiedEmail}
			}

			if inv, err := db_helpers.GetUserInvite(user.ID, tx); inv == nil {
				if body.InviteCode == "" {
					return &TypedTxErr{Status: http.StatusUnauthorized, Code: needsInvite}
				}
				if !db_helpers.InviteValid(body.InviteCode, tx) {
					if err == nil || errors.Is(err, gorm.ErrRecordNotFound) {
						return &TypedTxErr{Status: http.StatusUnauthorized, Code: _invalidInvite}
					}
					return err
				}
				if err := db_helpers.ConsumeInvite(body.InviteCode, user.ID, tx); err != nil {
					return err
				}
			}
			loggedUser = user
			return nil
		})
		if err != nil {
			if unverified != nil {
				// Só chega aqui quem acertou a senha: reenvia o link.
				shared.SendEmailVerification(unverified.ID, unverified.Email)
			}
			shared.FailErr(c, err)
			return
		}
		shared.WithSecondFactor(c, loggedUser, false, GetWriteDB(), user_account_common.ActionFinishLogin, shared.UserPayload{UserID: loggedUser.ID})
	})

	// Fim do login (senha ou OAuth) depois do segundo fator: cria a sessão e define o cookie token.
	pending.Register(user_account_common.ActionFinishLogin, func(c *gin.Context, raw json.RawMessage, v pending.Verified) {
		var p shared.UserPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}

		var token *string
		var email string
		err := GetWriteDB().Transaction(func(tx *gorm.DB) error {
			// Vale para senha e OAuth: conta banida ou sem convite não abre sessão.
			if code, err := db_helpers.LoginBlock(p.UserID, tx); err != nil {
				return err
			} else if code != 0 {
				return &TypedTxErr{Status: http.StatusForbidden, Code: code}
			}
			user, err := db_helpers.GetUserByID(p.UserID, tx)
			if err != nil {
				return err
			}
			if user == nil {
				return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
			}
			email = user.Email
			token, err = db_helpers.GenerateSessionWithPasskey(user, v.PasskeyID, tx, c)
			if err != nil || token == nil || *token == "" {
				return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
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
	})
}
