package shared

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
)

// SiteURL é o endereço público do site (SITE_URL; sem ele, https://DOMAIN), sem a barra final.
func SiteURL() string {
	if v := strings.TrimRight(os.Getenv("SITE_URL"), "/"); v != "" {
		return v
	}
	if domain := os.Getenv("DOMAIN"); domain != "" {
		return "https://" + domain
	}
	return "http://localhost:5173"
}

// DigestToken prova que o link de descadastro foi gerado por nós para esta conta.
func DigestToken(userID uint64) string {
	mac := hmac.New(sha256.New, []byte("digest-unsubscribe:"+os.Getenv("SECRETS_KEY")))
	fmt.Fprintf(mac, "%d", userID)
	return hex.EncodeToString(mac.Sum(nil))
}

// DigestTokenValid compara em tempo constante.
func DigestTokenValid(userID uint64, token string) bool {
	return hmac.Equal([]byte(DigestToken(userID)), []byte(token))
}

func digestExcerpt(post *_db.Post) string {
	text := strings.TrimSpace(post.Title)
	for _, f := range post.Fragments {
		if text != "" {
			break
		}
		text = strings.TrimSpace(f.Content)
	}
	text = strings.Join(strings.Fields(text), " ")
	if r := []rune(text); len(r) > 90 {
		text = string(r[:90]) + "…"
	}
	if text == "" {
		text = "Postagem de @" + post.Profile.Username
	}
	return text
}

// DigestEmail monta o resumo.
func DigestEmail(userID uint64, posts []_db.Post) extra.Email {
	site := SiteURL()
	q := url.Values{"u": {fmt.Sprint(userID)}, "t": {DigestToken(userID)}}.Encode()
	items := make([]extra.EmailItem, 0, len(posts))
	for i := range posts {
		p := &posts[i]
		where := "@" + p.Profile.Username
		if p.Community != nil && p.Community.Name != "" {
			where += " em c/" + p.Community.Name
		}
		items = append(items, extra.EmailItem{Title: digestExcerpt(p), Text: fmt.Sprintf("%s · %d votos", where, p.Score), URL: fmt.Sprintf("%s/p/%d", site, p.ID)})
	}
	return extra.Email{
		Subject:            "O que você perdeu na Hauz.dev",
		Title:              "Veja o que rolou enquanto você esteve fora",
		Paragraphs:         []string{"Faz duas semanas que você não passa por aqui. Separamos algumas postagens que podem te interessar:"},
		Items:              items,
		ActionLabel:        "Abrir a Hauz.dev",
		ActionURL:          site,
		Note:               "Você recebe este resumo quando passa duas semanas sem abrir a Hauz.dev, e nunca mais de um a cada duas semanas. Não quer mais recebê-lo? Use o botão Desinscrever abaixo ou desligue o resumo nas configurações de notificações.",
		UnsubscribeURL:     site + "/unsubscribe?" + q,
		UnsubscribePostURL: site + "/api/v1/user/account/unsubscribe?" + q,
	}
}

// RunDigests manda o resumo a quem está há DigestEvery sem abrir o site. Quem não tem nada novo para ver
// também é marcado, para a fila andar.
func RunDigests(now time.Time) error {
	recipients, err := db_helpers.ListDigestRecipients(now, 200, nil)
	if err != nil {
		return err
	}
	for _, r := range recipients {
		posts, err := db_helpers.ListDigestPosts(r.ProfileID, r.LastSeen, nil)
		if err != nil {
			log.Println("resumo: falha ao escolher as postagens:", err)
			continue
		}
		if err := db_helpers.MarkDigestSent(r.UserID, now, nil); err != nil {
			log.Println("resumo: falha ao anotar o envio:", err)
			continue
		}
		if len(posts) == 0 {
			continue
		}
		if err := SendMail(r.Email, DigestEmail(r.UserID, posts)); err != nil {
			log.Println("resumo: falha ao enviar:", err)
		}
	}
	return nil
}

// StartDigestJob roda RunDigests de hora em hora; o lock no Redis evita que várias instâncias mandem o mesmo.
func StartDigestJob() {
	go func() {
		for {
			cx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			first, err := extra.Redis().SetNX(cx, "digest:lock", 1, 50*time.Minute).Result()
			cancel()
			if err == nil && first {
				if err := RunDigests(time.Now()); err != nil {
					log.Println("resumo: job falhou:", err)
				}
			}
			time.Sleep(time.Hour)
		}
	}()
}

// UnsubscribeDigest cancela o resumo da conta.
func UnsubscribeDigest(userID uint64, tx *gorm.DB) error {
	if tx == nil {
		tx = db.GetWriteDB()
	}
	if _, err := db_helpers.GetUserSettings(userID, tx); err != nil {
		return err
	}
	return db_helpers.UpdateUserSettings(userID, map[string]interface{}{"email_digest": false}, tx)
}
