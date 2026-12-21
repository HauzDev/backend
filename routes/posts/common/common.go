// Package posts_common reúne o que as rotas de /posts (em qualquer subpasta) compartilham.
package posts_common

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	db_tables "hauz.dev/api/db/tables"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	. "hauz.dev/api/extra/errorz"
	"hauz.dev/api/routes/shared"
)

const (
	MaxPostTextSize  = 5000
	ThreadTextFactor = 3

	InvalidPostData    = 1001
	PostTooLong        = 1002
	CommentsNotAllowed = 1003 // O autor da postagem pai não aceita seus comentários (comments_from)
	ChannelRequired    = 1004 // Postagem em comunidade precisa de channel_id
	RulesPending       = 1007 // Falta aceitar as regras da comunidade ou do canal
)

const (
	HoneypotCommunity = "honeypot"
	HoneypotChannel   = "nao-poste"
)

const (
	InvalidPostMedia = 1005 // Imagem inexistente, de outra conta ou já usada
	PostMediaTooBig  = 1006 // Imagens da postagem passam de 100 MiB
)

func ConvertPostFragmentsToDB(fragments []PostFragment) []_db.PostFragment {
	dbFragments := make([]_db.PostFragment, len(fragments))
	for i, frag := range fragments {
		var endsAt *time.Time
		if frag.EndsAt > 0 {
			deadline := time.Now().UTC().Add(time.Duration(frag.EndsAt) * time.Minute)
			endsAt = &deadline
		}

		options := make([]_db.PollOption, len(frag.Options))
		for j, option := range frag.Options {
			options[j] = _db.PollOption{Option: option}
		}

		dbFragments[i] = _db.PostFragment{
			Type:    frag.Type,
			Content: frag.Content,
			Title:   frag.Title,
			Options: options,
			EndsAt:  endsAt,
		}
	}
	return dbFragments
}

// checkContent devolve o tamanho do texto de uma postagem e o código de erro do conteúdo, ou 0.
func CheckContent(fragments []PostFragment) (int, int) {
	length := 0
	for _, frag := range fragments {
		switch frag.Type {
		case db_enums.PostFragmentText:
			length += utf8.RuneCountInString(frag.Content)
		}
	}
	if length > MaxPostTextSize {
		return length, PostTooLong
	}
	return length, 0
}

// communityChannel confere se o perfil pode escrever no canal da comunidade e o devolve.
func CommunityChannel(community *tables.Community, channelID *uint64, profile *tables.Profile, permission db_enums.CommunityPerm, tx *gorm.DB) (*tables.CommunityChannel, error) {
	if channelID == nil {
		return nil, shared.Err(http.StatusBadRequest, ChannelRequired)
	}
	if err := CheckHoneypot(community, channelID, tx); err != nil {
		return nil, err
	}
	restricted, err := db_helpers.ProfileRestrictedInCommunity(community.ID, profile.ID, tx)
	if err != nil {
		return nil, err
	}
	if restricted {
		return nil, shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
	}
	member, err := db_helpers.ViewerMember(community, profile, tx)
	if err != nil {
		return nil, err
	}
	// Sem acesso à comunidade (privada) ou ao canal: a mesma resposta.
	channel, err := db_helpers.GetCommunityChannelByID(*channelID, community, member, tx)
	if err != nil || channel == nil {
		return nil, shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
	}
	if channel.Type != db_enums.CommunityChannelTypeForum {
		return nil, shared.Err(http.StatusBadRequest, InvalidPostData)
	}
	if !db_helpers.ProfileHasPermissionCommunity(channel.Permissions, permission) {
		return nil, shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
	}
	pending, err := db_helpers.RulesPending(community.ID, channel.ID, profile.ID, tx)
	if err != nil {
		return nil, err
	}
	if pending {
		return nil, shared.Err(http.StatusForbidden, RulesPending)
	}
	return channel, nil
}

// shareDestination resolve a comunidade e o canal de um repost ou citação (nil, nil: no perfil).
func ShareDestination(original *tables.Post, name *string, channelID *uint64, profile *tables.Profile, tx *gorm.DB) (*tables.Community, *tables.CommunityChannel, error) {
	if name == nil {
		if channelID != nil {
			return nil, nil, shared.Err(http.StatusBadRequest, api_errors.InvalidCommunity)
		}
		return nil, nil, nil
	}
	community, err := db_helpers.GetCommunityByName(*name, tx)
	if err != nil {
		return nil, nil, err
	}
	if community == nil {
		return nil, nil, shared.Err(http.StatusBadRequest, api_errors.InvalidCommunity)
	}
	// Postagem de comunidade privada não sai dela.
	if original.Community != nil && original.Community.ID != community.ID && original.Community.Visibility == db_enums.CommunityVisibilityTypePrivate {
		return nil, nil, shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
	}
	channel, err := CommunityChannel(community, channelID, profile, db_enums.CommunityPermPost, tx)
	if err != nil {
		return nil, nil, err
	}
	// Repostar ou citar postagem de outra comunidade exige CommunityPermShareExternal no canal de destino.
	if original.CommunityID != nil && *original.CommunityID != community.ID &&
		!db_helpers.ProfileHasPermissionCommunity(channel.Permissions, db_enums.CommunityPermShareExternal) {
		return nil, nil, shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
	}
	return community, channel, nil
}

// errHoneypot: 401 devolvido a quem cai na armadilha (a sessão é apagada por punishHoneypot).
var ErrHoneypot = shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)

// checkHoneypot devolve errHoneypot se o destino é o canal "nao-poste" da comunidade "honeypot".
// Vale para postar, comentar, repostar e citar, e vem antes de qualquer checagem de permissão.
func CheckHoneypot(community *tables.Community, channelID *uint64, tx *gorm.DB) error {
	if community == nil || channelID == nil || community.LcName != HoneypotCommunity {
		return nil
	}
	chP, err := db_helpers.GetCommunityChannelRow(*channelID, community.ID, tx)
	if err != nil {
		return err
	}
	ch := *chP
	if ch.ID != 0 && strings.EqualFold(ch.Name, HoneypotChannel) {
		return ErrHoneypot
	}
	return nil
}

// punishHoneypot apaga a sessão atual e limpa o cookie se err for errHoneypot.
// Roda fora da transação, senão o rollback desfaria o logout.
func PunishHoneypot(c *gin.Context, err error) {
	if !errors.Is(err, ErrHoneypot) {
		return
	}
	if s, e := extra.SessionByCtx(c); e == nil && s != nil && s.UserId != nil {
		db_helpers.DeleteSessionOfUser(s.Id, *s.UserId)
	}
	c.SetCookie("token", "", -1, "/", "", extra.IsProduction, true)
}

// IDs passam de 2^53: o decoder preserva os números inteiros.
func NewNumberDecoder(r io.Reader) *json.Decoder {
	d := json.NewDecoder(r)
	d.UseNumber()
	return d
}

func IDText(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case json.Number:
		return t.String()
	}
	return ""
}

// resolveMedia converte os fragmentos para o banco, conferindo os arquivos pedidos. postID é zero em
// postagem nova.
func ResolveMedia(userID, postID uint64, fragments []PostFragment, tx *gorm.DB) ([]db_tables.PostFragment, error) {
	out := ConvertPostFragmentsToDB(fragments)
	keys := make([][]string, len(fragments))
	for i, fragment := range fragments {
		keys[i] = fragment.PID
	}
	return out, MediaErr(db_helpers.ResolvePostMedia(userID, postID, out, keys, tx))
}

func MediaErr(err error) error {
	switch {
	case errors.Is(err, db_helpers.ErrInvalidMedia):
		return &TypedTxErr{Status: http.StatusBadRequest, Code: InvalidPostMedia}
	case errors.Is(err, db_helpers.ErrPostMediaTooBig):
		return &TypedTxErr{Status: http.StatusBadRequest, Code: PostMediaTooBig}
	}
	return err
}
