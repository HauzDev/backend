package shared

import (
	"context"
	"fmt"
	"log"
	"time"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
)

// Os e-mails importantes têm dois freios: um por assunto a cada notificationMailCooldown e, somando
// todos, no máximo notificationMailDaily por dia.
const (
	notificationMailCooldown = 6 * time.Hour
	notificationMailDaily    = 5
)

func init() {
	db_helpers.EmailNotification = func(email string, userID uint64, t db_enums.NotificationType) {
		go SendNotificationEmail(email, userID, t)
	}
}

func sendNotice(to string, m extra.Email) {
	if err := SendMail(to, m); err != nil {
		log.Println("Erro enviando aviso por e-mail:", err)
	}
}

// SendNewSessionNotice avisa que alguém entrou na conta.
func SendNewSessionNotice(email, userAgent, ip string) {
	sendNotice(email, extra.Email{
		Subject: "Novo acesso à sua conta na Hauz.dev",
		Title:   "Alguém entrou na sua conta",
		Paragraphs: []string{
			"Uma nova sessão foi aberta na sua conta em " + time.Now().UTC().Format("02/01/2006 15:04") + " (UTC).",
			"Dispositivo: " + userAgent,
			"Endereço IP: " + ip,
			"Foi você? Então não precisa fazer nada.",
			"Não reconhece este acesso? Troque sua senha agora e encerre as outras sessões nas configurações de segurança.",
		},
	})
}

// SendSuspensionNotice avisa de uma suspensão (until preenchido) ou de um banimento (nil).
func SendSuspensionNotice(email, reason string, until *time.Time) {
	title, detail := "Sua conta foi banida", "Sua conta na Hauz.dev foi banida permanentemente."
	if until != nil {
		title = "Sua conta foi suspensa"
		detail = "Sua conta na Hauz.dev está suspensa até " + until.UTC().Format("02/01/2006 15:04") + " (UTC). Depois disso, ela volta a funcionar normalmente."
	}
	paragraphs := []string{detail}
	if reason != "" {
		paragraphs = append(paragraphs, "Motivo: "+reason)
	}
	sendNotice(email, extra.Email{Subject: title + " na Hauz.dev", Title: title, Paragraphs: paragraphs})
}

// SendNotificationEmail manda um aviso importante, se os freios deixarem. O e-mail não repete o
// conteúdo: só diz que há algo para ver.
func SendNotificationEmail(email string, userID uint64, t db_enums.NotificationType) {
	cx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	first, err := extra.Redis().SetNX(cx, fmt.Sprintf("notifmail:%d:%s", userID, t), 1, notificationMailCooldown).Result()
	if err != nil || !first {
		if err != nil {
			log.Println("Erro limitando o aviso por e-mail:", err)
		}
		return
	}
	day := fmt.Sprintf("notifmail:%d:%s", userID, time.Now().UTC().Format("2006-01-02"))
	sent, err := extra.Redis().Incr(cx, day).Result()
	if err != nil {
		log.Println("Erro limitando o aviso por e-mail:", err)
		return
	}
	extra.Redis().Expire(cx, day, 24*time.Hour)
	if sent > notificationMailDaily {
		return
	}
	sendNotice(email, extra.Email{
		Subject:     "Você tem um aviso importante na Hauz.dev",
		Title:       "Há um aviso importante para você",
		Paragraphs:  []string{"Uma notificação importante está esperando por você na Hauz.dev."},
		ActionLabel: "Ver notificações",
		ActionURL:   SiteURL() + "/notifications",
		Note:        "Você recebe este e-mail porque ligou os avisos importantes por e-mail. Para escolher quais avisos chegam, ou parar de recebê-los, abra as configurações de notificações.",
	})
}
