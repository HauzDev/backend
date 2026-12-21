package posts_common

import (
	"strings"
	"testing"
)

func TestFragmentValidate(t *testing.T) {
	ten := strings.Split(strings.Repeat("a,", MaxPollOptions-1)+"a", ",")
	eleven := append(append([]string{}, ten...), "a")
	cases := []struct {
		name  string
		f     PostFragment
		valid bool
	}{
		{"texto", PostFragment{Type: "TEXT", Content: "oi"}, true},
		{"texto vazio", PostFragment{Type: "TEXT", Content: " "}, false},
		{"texto com título", PostFragment{Type: "TEXT", Content: "a", Title: "t"}, false},
		{"imagem", PostFragment{Type: "IMAGE", PID: []string{"a"}}, true},
		{"imagem sem pid", PostFragment{Type: "IMAGE"}, false},
		{"imagens demais", PostFragment{Type: "IMAGE", PID: eleven}, false},
		{"imagem com texto", PostFragment{Type: "IMAGE", PID: []string{"a"}, Content: "x"}, false},
		{"enquete", PostFragment{Type: "POLL", Title: "t", Options: ten, EndsAt: MaxPollDurationMinutes}, true},
		{"enquete sem título", PostFragment{Type: "POLL", Options: ten, EndsAt: 1}, false},
		{"uma opção", PostFragment{Type: "POLL", Title: "t", Options: ten[:1], EndsAt: 1}, false},
		{"opções demais", PostFragment{Type: "POLL", Title: "t", Options: eleven, EndsAt: 1}, false},
		{"sem prazo", PostFragment{Type: "POLL", Title: "t", Options: ten}, false},
		{"prazo longo", PostFragment{Type: "POLL", Title: "t", Options: ten, EndsAt: MaxPollDurationMinutes + 1}, false},
		{"enquete com texto", PostFragment{Type: "POLL", Title: "t", Options: ten, EndsAt: 1, Content: "x"}, false},
		{"tipo desconhecido", PostFragment{Type: "X"}, false},
	}
	for _, c := range cases {
		if err := c.f.Validate(); (err == nil) != c.valid {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if (PostBody{}).Validate() == nil || (PostBody{Data: []PostFragment{cases[0].f}}).Validate() != nil {
		t.Error("PostBody.Validate")
	}
}
