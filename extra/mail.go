package extra

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed mailassets/email.html
var emailLayout string

//go:embed mailassets/logo.png
var emailLogo []byte

var emailTemplate = template.Must(template.New("email").Parse(emailLayout))

const emailLogoID = "hauz-logo"

// ResendEndpoint e resendClient são trocados nos testes.
var (
	ResendEndpoint = "https://api.resend.com/emails"
	resendClient   = http.DefaultClient
)

// EmailItem é um destaque da mensagem (uma postagem, por exemplo), com link.
type EmailItem struct {
	Title string
	Text  string
	URL   string
}

// Email é o conteúdo de uma mensagem. Todo e-mail sai pelo mesmo layout HTML da Hauz,
// acompanhado da versão em texto puro.
type Email struct {
	Subject     string
	Title       string
	Paragraphs  []string
	ActionLabel string // texto do botão
	ActionURL   string // sem ela, não há botão
	Note        string // observação no rodapé do cartão
	Items       []EmailItem
	// Descadastro (e-mails que não são da conta, como o resumo): link para a página e, para o
	// "cancelar inscrição" do próprio leitor de e-mail (List-Unsubscribe), o endereço que aceita POST.
	UnsubscribeURL     string
	UnsubscribePostURL string
}

// Text é a versão em texto puro.
func (m Email) Text() string {
	parts := append([]string{m.Title}, m.Paragraphs...)
	for _, item := range m.Items {
		parts = append(parts, strings.TrimSpace(item.Title+"\n"+item.Text+"\n"+item.URL))
	}
	if m.ActionURL != "" {
		parts = append(parts, m.ActionLabel+":\n"+m.ActionURL)
	}
	if m.Note != "" {
		parts = append(parts, m.Note)
	}
	if m.UnsubscribeURL != "" {
		parts = append(parts, "Desinscrever:\n"+m.UnsubscribeURL)
	}
	return strings.Join(parts, "\n\n") + "\n"
}

// HTML é a mensagem no layout da Hauz; o logo é referenciado como anexo (cid).
func (m Email) HTML() (string, error) {
	var out bytes.Buffer
	err := emailTemplate.Execute(&out, struct {
		Email
		LogoID string
	}{m, emailLogoID})
	return out.String(), err
}

type resendAttachment struct {
	Filename    string `json:"filename"`
	Content     []byte `json:"content"` // vai em base64
	ContentType string `json:"content_type"`
	ContentID   string `json:"content_id"`
}

type resendRequest struct {
	From        string             `json:"from"`
	To          []string           `json:"to"`
	Subject     string             `json:"subject"`
	HTML        string             `json:"html"`
	Text        string             `json:"text"`
	Attachments []resendAttachment `json:"attachments"`
	Headers     map[string]string  `json:"headers,omitempty"`
}

// SendMail envia pela API do Resend (RESEND_API_KEY, EMAIL_FROM).
// Sem RESEND_API_KEY, em desenvolvimento, a mensagem só vai para o log.
func SendMail(to string, m Email) error {
	key := os.Getenv("RESEND_API_KEY")
	if key == "" {
		if IsProduction {
			return errors.New("RESEND_API_KEY não definida")
		}
		log.Printf("E-mail (Resend desligado) para %s: %s\n%s", to, m.Subject, m.Text())
		return nil
	}
	html, err := m.HTML()
	if err != nil {
		return err
	}
	var headers map[string]string
	if m.UnsubscribePostURL != "" {
		headers = map[string]string{
			"List-Unsubscribe":      "<" + m.UnsubscribePostURL + ">",
			"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
		}
	}
	body, err := json.Marshal(resendRequest{
		Headers: headers,
		From:    os.Getenv("EMAIL_FROM"),
		To:      []string{to},
		Subject: m.Subject,
		HTML:    html,
		Text:    m.Text(),
		Attachments: []resendAttachment{
			{Filename: "hauz.png", Content: emailLogo, ContentType: "image/png", ContentID: emailLogoID},
		},
	})
	if err != nil {
		return err
	}
	cx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cx, http.MethodPost, ResendEndpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, err := resendClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode > 299 {
		detail, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
		return fmt.Errorf("Resend respondeu %d: %s", res.StatusCode, detail)
	}
	return nil
}
