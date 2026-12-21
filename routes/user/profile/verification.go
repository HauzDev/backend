package user_profile_route_group

import (
	"net/url"
	"strings"
	"unicode/utf8"
)

const (
	verificationAlready      = 1001 // O perfil já é verificado
	verificationTooSoon      = 1002 // Já pediu nos últimos 6 meses
	verificationEmailPending = 1003 // E-mail não verificado

	verificationIntervalMonths = 6
	maxVerificationLinks       = 5
)

type verificationBody struct {
	FullName string   `json:"full_name"`
	Message  string   `json:"message"`
	Proof    string   `json:"proof"`
	Links    []string `json:"links"`
}

// normalize apara os textos e confere os tamanhos e os links.
func (b *verificationBody) normalize() bool {
	between := func(s *string, min, max int) bool {
		*s = strings.TrimSpace(*s)
		n := utf8.RuneCountInString(*s)
		return n >= min && n <= max
	}
	if !between(&b.FullName, 3, 100) || !between(&b.Message, 30, 2000) || !between(&b.Proof, 30, 2000) ||
		len(b.Links) < 1 || len(b.Links) > maxVerificationLinks {
		return false
	}
	for i := range b.Links {
		if !between(&b.Links[i], 1, 300) {
			return false
		}
		u, err := url.Parse(b.Links[i])
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return false
		}
	}
	return true
}
