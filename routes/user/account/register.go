package user_account

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"

	. "hauz.dev/api/extra/errorz"
)

// Códigos de resposta da API de conta.
const (
	weakPassword  = 1001
	emailInUse    = 1002
	invalidInvite = 1003
)

type registerRequest struct {
	Email         string `json:"email" binding:"required,email,max=255"`
	Password      string `json:"password" binding:"required,max=1024"`
	TermsAccepted bool   `json:"terms_accepted" binding:"required,eq=true"`
	InviteCode    string `json:"invite_code" binding:"required"`
}

// POST /v1/user/account/register
func accountRegister(c *gin.Context) {
	var body registerRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": api_errors.MissingArgs, "timestamp": extra.GetTime()})
		return
	}
	body.Email = strings.ToLower(strings.Trim(body.Email, " 	"))
	// Pede captcha (erro 2) se TURNSTILE_SECRET_KEY estiver configurado.
	shared.WithCaptcha(c, actionRegister, body)
}

const actionRegister = "account.register" // payload: registerRequest (cifrado no Redis)

func init() {
	// Continuação do cadastro depois do captcha.
	pending.Register(actionRegister, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var body registerRequest
		if !shared.LoadPayload(c, raw, &body) {
			return
		}
		if !extra.PasswordGetEntropy(body.Password, body.Email) {
			shared.Fail(c, http.StatusBadRequest, weakPassword)
			return
		}

		// A resposta só é enviada após o commit da transação.
		var userID uint64
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			// O convite vem primeiro: sem um válido, não dá para descobrir quais e-mails têm conta.
			if !db_helpers.InviteValid(body.InviteCode, tx) {
				return &TypedTxErr{Status: http.StatusBadRequest, Code: invalidInvite}
			}
			if db_helpers.EmailUsed(body.Email, tx) {
				return &TypedTxErr{Status: http.StatusBadRequest, Code: emailInUse}
			}
			hash, err := extra.PasswordHash(body.Password)
			if err != nil {
				return err
			}
			acc, err := db_helpers.CreateAcc(body.Email, hash, body.InviteCode, tx)
			if err != nil {
				if errors.Is(err, db_helpers.ErrInviteUnavailable) {
					return &TypedTxErr{Status: http.StatusBadRequest, Code: invalidInvite}
				}
				return err
			}
			if acc == nil || *acc == 0 {
				return errors.New("conta criada com id de usuário inválido")
			}
			userID = *acc
			return nil
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		code, message := "CHECK_MAIL", "Conta criada! Confira seu e-mail para continuar."
		if extra.EmailVerificationRequired() {
			shared.SendEmailVerification(userID, body.Email)
		} else {
			code, message = "ACCOUNT_CREATED", "Conta criada! Você já pode entrar."
		}
		c.JSON(http.StatusCreated, gin.H{"success": true, "message_code": code, "message": message})
	})
}
