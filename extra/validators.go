package extra

import (
	"regexp"
	"slices"
	"strings"
)

var UsernameRegex = regexp.MustCompile(`^[A-Za-z0-9_]{3,30}$`)
var CommunityNameRegex = regexp.MustCompile(`^[A-Za-z0-9]{2,30}$`)

var blockedUsernames = []string{
	// Alguns nomes de pessoas
	"gui",
	"guidf",
	"anthony",
	"jose",
	"julia",
	"pedro",
	"miguel",
	"laura",
	"maria",
	"arthur",
	"joao",
	"helena",
	"alice",
	"ravi",
	"francisco",

	// Hauz
	"hauz",
	"hauzdev",

	// Rotas do site
	"home",
	"com",
	"profile",
	"perfil",
	"api",

	// Nomes privados
	"rio",
	"arroz",
	"admin",
	"adm",
}

var blockedCommunityNames = []string{
	"search",
}

func ValidateUsername(username string) bool {
	return UsernameRegex.MatchString(username)
}

// MaxUsernameLength é o limite dos usernames novos (criação do perfil e troca).
const MaxUsernameLength = 21

func ValidateCommunityName(name string) bool {
	return CommunityNameRegex.MatchString(name)
}

func IsUsernameBlocked(username string) bool {
	username = strings.ToLower(strings.TrimSpace(username))
	if strings.HasPrefix(username, "hauz") || strings.HasSuffix(username, "hauz") {
		return true
	}
	if slices.Contains(blockedUsernames, username) {
		return true
	}
	return false
}

func IsCommunityNameBlocked(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	if strings.Contains(name, "hauz") {
		return true
	}
	if slices.Contains(blockedCommunityNames, name) || slices.Contains(blockedUsernames, name) {
		return true
	}
	return false
}
