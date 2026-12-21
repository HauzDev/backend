package extra

import (
	"net/url"
	"regexp"
	"strings"
)

// MaxLinkURL é o tamanho máximo da URL de um canal de link.
const MaxLinkURL = 2048

// Como o navegador escreve o host (IDN em punycode; IPv6 entre colchetes).
var domainPattern = regexp.MustCompile(`^([a-z0-9_-]+(\.[a-z0-9_-]+)*|\[[0-9a-f:.]+\])$`)

// ValidateLinkURL aceita só endereços http(s) completos e sem usuário ou senha.
func ValidateLinkURL(value string) bool {
	if len(value) > MaxLinkURL {
		return false
	}
	u, err := url.Parse(value)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" && u.User == nil
}

// NormalizeDomain devolve o domínio em minúsculas e sem ponto final, ou false se não for um.
func NormalizeDomain(value string) (string, bool) {
	domain := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(value)), ".")
	if len(domain) > 253 || !domainPattern.MatchString(domain) {
		return "", false
	}
	return domain, true
}
