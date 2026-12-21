package user_profile_route_group

import (
	"regexp"
	"strings"
)

// socials_req são as contas em outras redes. Ausente não muda; vazio remove.
type socials_req struct {
	Twitter   *string `json:"twitter"`
	Youtube   *string `json:"youtube"`
	Reddit    *string `json:"reddit"`
	Instagram *string `json:"instagram"`
	Discord   *string `json:"discord"`
	Github    *string `json:"github"`
}

// O valor vira parte de um endereço: só o que cada rede aceita como nome (o tamanho também é o da rede).
var (
	twitterName   = regexp.MustCompile(`^[A-Za-z0-9_]{1,15}$`)
	youtubeName   = regexp.MustCompile(`^[A-Za-z0-9._-]{3,30}$`)
	redditName    = regexp.MustCompile(`^[A-Za-z0-9_-]{3,20}$`)
	instagramName = regexp.MustCompile(`^[A-Za-z0-9_](\.?[A-Za-z0-9_]){0,29}$`)
	discordName   = regexp.MustCompile(`^[a-z0-9_.]{2,32}$`) // aceita também os IDs numéricos já salvos
	githubName    = regexp.MustCompile(`^[A-Za-z0-9](-?[A-Za-z0-9]){0,38}$`)
)

// apply põe em updates as redes enviadas; false se alguma for inválida.
func (s socials_req) apply(updates map[string]interface{}) bool {
	for _, social := range []struct {
		column string
		value  *string
		valid  *regexp.Regexp
		max    int
	}{
		{"twitter", s.Twitter, twitterName, 15},
		{"youtube", s.Youtube, youtubeName, 30},
		{"reddit", s.Reddit, redditName, 20},
		{"instagram", s.Instagram, instagramName, 30},
		{"discord", s.Discord, discordName, 32},
		{"github", s.Github, githubName, 39},
	} {
		if social.value == nil {
			continue
		}
		value := strings.TrimSpace(*social.value)
		// O Discord não diferencia maiúsculas: o nome de usuário é sempre minúsculo.
		if social.column == "discord" {
			value = strings.ToLower(value)
		}
		if value != "" && (len(value) > social.max || !social.valid.MatchString(value)) {
			return false
		}
		updates[social.column] = value
	}
	return true
}
