package shared

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"time"

	"github.com/redis/go-redis/v9"

	"hauz.dev/api/extra"
)

const (
	emailTokenTTL     = 24 * time.Hour
	emailSendCooldown = 5 * time.Minute
	emailResendWait   = time.Minute
)

// SendMail é trocado nos testes.
var SendMail = extra.SendMail

// EmailToken é o que o link de confirmação comprova: esta conta controla este endereço.
type EmailToken struct {
	UserID uint64 `json:"user_id"`
	Email  string `json:"email"`
}

func emailTokenKey(token string) string { return "emailverify:" + extra.Sha256(token) }

// SendEmailVerification envia o link de confirmação, no máximo um a cada emailSendCooldown por endereço.
// Falhas só vão para o log: o próximo login com a senha certa tenta de novo.
// Com a verificação desligada (EMAIL_VERIFICATION_REQUIRED=false), não envia nada.
func SendEmailVerification(userID uint64, email string) {
	if !extra.EmailVerificationRequired() {
		return
	}
	cx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cooldown := fmt.Sprintf("emailverify:sent:%d:%s", userID, extra.Sha256(email))
	first, err := extra.Redis().SetNX(cx, cooldown, 1, emailSendCooldown).Result()
	if err != nil {
		log.Println("Erro enviando a confirmação de e-mail:", err)
		return
	}
	if !first {
		return
	}
	err = func() error {
		token, err := extra.GenString(40)
		if err != nil {
			return err
		}
		data, err := json.Marshal(EmailToken{UserID: userID, Email: email})
		if err != nil {
			return err
		}
		if err := extra.Redis().Set(cx, emailTokenKey(token), data, emailTokenTTL).Err(); err != nil {
			return err
		}
		link, err := url.Parse(os.Getenv("EMAIL_VERIFY_URL"))
		if err != nil {
			return err
		}
		q := link.Query()
		q.Set("token", token)
		link.RawQuery = q.Encode()
		return SendMail(email, extra.Email{
			Subject:     "Confirme seu e-mail para entrar na Hauz.dev",
			Title:       "Falta só confirmar seu e-mail",
			Paragraphs:  []string{"Use o botão abaixo para confirmar que este endereço é seu. O link vale por 24 horas."},
			ActionLabel: "Confirmar e-mail",
			ActionURL:   link.String(),
			Note:        "Não criou uma conta na Hauz.dev? Pode ignorar esta mensagem.",
		})
	}()
	if err != nil {
		log.Println("Erro enviando a confirmação de e-mail:", err)
		extra.Redis().Del(cx, cooldown)
	}
}

// ResendEmailVerification é o reenvio pedido pela pessoa: um por emailResendWait, sem esperar o
// intervalo dos envios automáticos. false se ainda é cedo.
func ResendEmailVerification(userID uint64, email string) (bool, error) {
	cx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	first, err := extra.Redis().SetNX(cx, fmt.Sprintf("emailverify:resend:%d", userID), 1, emailResendWait).Result()
	if err != nil || !first {
		return false, err
	}
	if err := extra.Redis().Del(cx, fmt.Sprintf("emailverify:sent:%d:%s", userID, extra.Sha256(email))).Err(); err != nil {
		return false, err
	}
	SendEmailVerification(userID, email)
	return true, nil
}

// TakeEmailToken consome o token (uso único). (nil, nil) se ele não existir ou tiver expirado.
func TakeEmailToken(token string) (*EmailToken, error) {
	cx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	data, err := extra.Redis().GetDel(cx, emailTokenKey(token)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var t EmailToken
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, err
	}
	return &t, nil
}
