package webhooks_routes_group

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// resendTolerance é o quanto o relógio do Resend pode diferir do nosso.
const resendTolerance = 5 * time.Minute

type resendEvent struct {
	Type string `json:"type"`
	Data struct {
		To           []string `json:"to"`
		Email        string   `json:"email"`
		Unsubscribed bool     `json:"unsubscribed"`
	} `json:"data"`
}

// verifyResendSignature confere a assinatura do webhook (Svix): HMAC-SHA256 de "id.timestamp.corpo" com a
// chave RESEND_WEBHOOK_SECRET (whsec_...).
func verifyResendSignature(h http.Header, body []byte, now time.Time) bool {
	secret := strings.TrimPrefix(os.Getenv("RESEND_WEBHOOK_SECRET"), "whsec_")
	key, err := base64.StdEncoding.DecodeString(secret)
	if err != nil || len(key) == 0 {
		return false
	}
	id, stamp := h.Get("svix-id"), h.Get("svix-timestamp")
	sec, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil || id == "" {
		return false
	}
	if d := now.Sub(time.Unix(sec, 0)); d > resendTolerance || d < -resendTolerance {
		return false
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + stamp + "."))
	mac.Write(body)
	want := mac.Sum(nil)
	for _, part := range strings.Fields(h.Get("svix-signature")) {
		v, ok := strings.CutPrefix(part, "v1,")
		if !ok {
			continue
		}
		if got, err := base64.StdEncoding.DecodeString(v); err == nil && hmac.Equal(got, want) {
			return true
		}
	}
	return false
}

// POST /v1/webhooks/resend
// Se o e-mail marcou o resumo como spam ou cancelou a inscrição no Resend, a inscrição acaba na hora.
func resendWebhook(c *gin.Context) {
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
	if err != nil || !verifyResendSignature(c.Request.Header, body, time.Now()) {
		shared.Fail(c, http.StatusUnauthorized, api_errors.NeedsLogin)
		return
	}
	var event resendEvent
	if json.Unmarshal(body, &event) != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	var emails []string
	switch event.Type {
	case "email.complained":
		emails = event.Data.To
	case "contact.updated", "contact.created":
		if event.Data.Unsubscribed {
			emails = []string{event.Data.Email}
		}
	}
	for _, email := range emails {
		if email == "" {
			continue
		}
		if _, err := db_helpers.UnsubscribeDigestByEmail(email, db.GetWriteDB()); err != nil {
			shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
			return
		}
	}
	c.Status(http.StatusNoContent)
}
