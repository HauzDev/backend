// Package profiles_username_common reúne o que as rotas de /profiles/:username (em qualquer subpasta) compartilham.
package profiles_username_common

import (
	"strings"
	"unicode/utf8"

	tables "hauz.dev/api/db/tables"
)

const (
	ProfileNotFound = 1001
	RelationHidden  = 1002 // Perfil privado (você não o segue) ou com relações ocultas

	AckHidden     = 1002 // Perfil privado que você não segue
	AckNotAllowed = 1003 // Vocês não são amigos, ou o perfil não aceita (acknowledgments_from / acknowledgment_comments_from)
	AckNotFound   = 1004 // Reconhecimento não existe, não é desse perfil ou ainda não foi aprovado
	AckMaxLength  = 500
)

func FollowStatus(f *tables.ProfileFollow) interface{} {
	if f == nil {
		return nil
	}
	return f.Status
}

func ValidAckText(s string) (string, bool) {
	s = strings.TrimSpace(s)
	n := utf8.RuneCountInString(s)
	return s, n >= 1 && n <= AckMaxLength
}
