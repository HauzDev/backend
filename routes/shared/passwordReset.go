package shared

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/url"
	"os"
	"time"

	"github.com/redis/go-redis/v9"

	"hauz.dev/api/extra"
)

const passwordResetTTL = time.Hour

// PasswordResetToken é o que o link de recuperação comprova. PasswordHash é o resumo da senha
// na hora do pedido: depois de qualquer troca de senha, os links anteriores deixam de valer.
type PasswordResetToken struct {
	UserID       uint64 `json:"user_id"`
	PasswordHash string `json:"password_hash"`
}

func passwordResetKey(token string) string { return "passwordreset:" + extra.Sha256(token) }

// SendPasswordReset envia o link de nova senha, no máximo um a cada emailSendCooldown por conta.
// Falhas só vão para o log: a resposta da rota não pode revelar se o e-mail tem conta.
func SendPasswordReset(userID uint64, email, passwordHash string) {
	page := os.Getenv("PASSWORD_RESET_URL")
	if page == "" {
		log.Println("PASSWORD_RESET_URL não definida: o e-mail de recuperação de senha não foi enviado")
		return
	}
	cx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	cooldown := "passwordreset:sent:" + extra.Sha256(email)
	first, err := extra.Redis().SetNX(cx, cooldown, 1, emailSendCooldown).Result()
	if err != nil {
		log.Println("Erro enviando a recuperação de senha:", err)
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
		data, err := json.Marshal(PasswordResetToken{UserID: userID, PasswordHash: extra.Sha256(passwordHash)})
		if err != nil {
			return err
		}
		if err := extra.Redis().Set(cx, passwordResetKey(token), data, passwordResetTTL).Err(); err != nil {
			return err
		}
		link, err := url.Parse(page)
		if err != nil {
			return err
		}
		q := link.Query()
		q.Set("token", token)
		link.RawQuery = q.Encode()
		return SendMail(email, extra.Email{
			Subject:     "Recupere o acesso à sua conta na Hauz.dev",
			Title:       "Crie uma senha nova",
			Paragraphs:  []string{"Recebemos um pedido para redefinir a senha da sua conta. Use o botão abaixo para escolher uma nova; o link vale por 1 hora."},
			ActionLabel: "Criar senha nova",
			ActionURL:   link.String(),
			Note:        "Não pediu isso? Ignore esta mensagem: sua senha continua a mesma.",
		})
	}()
	if err != nil {
		log.Println("Erro enviando a recuperação de senha:", err)
		extra.Redis().Del(cx, cooldown)
	}
}

// PasswordReset lê o token; com consume, ele deixa de valer. (nil, nil) se não existir ou tiver expirado.
func PasswordReset(token string, consume bool) (*PasswordResetToken, error) {
	cx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	get := extra.Redis().Get
	if consume {
		get = extra.Redis().GetDel
	}
	data, err := get(cx, passwordResetKey(token)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var t PasswordResetToken
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, err
	}
	return &t, nil
}
