package extra

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendMailResend(t *testing.T) {
	var got resendRequest
	var auth string
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		w.WriteHeader(status)
	}))
	defer server.Close()
	previous, client := ResendEndpoint, resendClient
	ResendEndpoint, resendClient = server.URL, server.Client()
	defer func() { ResendEndpoint, resendClient = previous, client }()
	t.Setenv("RESEND_API_KEY", "re_teste")
	t.Setenv("EMAIL_FROM", "Hauz <nao-responda@teste.dev>")

	m := Email{Subject: "Assunto", Title: "Título", Paragraphs: []string{"<script>x</script>"},
		ActionLabel: "Abrir", ActionURL: "https://site.teste/?token=abc"}
	if err := SendMail("ana@teste.dev", m); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer re_teste" || got.From != "Hauz <nao-responda@teste.dev>" || got.To[0] != "ana@teste.dev" {
		t.Error("pedido:", auth, got.From, got.To)
	}
	if strings.Contains(got.HTML, "<script>") || !strings.Contains(got.HTML, `href="https://site.teste/?token=abc"`) {
		t.Error("html:", got.HTML)
	}
	if !strings.Contains(got.HTML, "cid:"+emailLogoID) || len(got.Attachments) != 1 || len(got.Attachments[0].Content) == 0 {
		t.Error("logo ausente")
	}
	if !strings.Contains(got.Text, "\nhttps://site.teste/?token=abc\n") {
		t.Error("texto:", got.Text)
	}

	status = http.StatusUnprocessableEntity
	if err := SendMail("ana@teste.dev", m); err == nil {
		t.Error("erro do Resend ignorado")
	}
}
