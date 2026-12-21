// Package oauth2common reúne o que as rotas de /oauth2 (em qualquer subpasta) compartilham.
package oauth2common

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

const (
	AppInvalidUsername = 1001 // Username fora do formato ou bloqueado
	AppUsernameTaken   = 1002 // Já existe (ou já existiu) um app com esse username
	AppImmutableField  = 1003 // username e confidential não mudam
	AppInvalidRedirect = 1004 // redirect_uri não aceita
	AppLimit           = 1005 // Limite de apps por conta
	AppNotFound        = 1006
	AppPublic          = 1007 // Apps públicos não têm secret

	MaxAppsPerAccount = 10 // contando os apagados, para não acumular usernames
	MaxRedirectURIs   = 10
)

type AppBody struct {
	Username     *string   `json:"username"`
	Confidential *bool     `json:"confidential"`
	Name         *string   `json:"name"`
	Description  *string   `json:"description"`
	Website      *string   `json:"website"`
	RedirectURIs *[]string `json:"redirect_uris"`
}

type AppView struct {
	ClientID string `json:"client_id"`
	tables.OAuthApp
	ID *struct{} `json:"id,omitempty"` // esconde o id numérico: o client_id é ele como texto
}

func View(app tables.OAuthApp) AppView {
	return AppView{ClientID: FormatID(app.ID), OAuthApp: app}
}

func IsLoopback(host string) bool {
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// validRedirectURI aceita https, http só para a própria máquina e esquemas de app nativo em
// domínio reverso (ex.: com.exemplo.app:/callback). Sem fragmento nem usuário/senha (RFC 8252).
func ValidRedirectURI(raw string) bool {
	if len(raw) > 500 || strings.ContainsAny(raw, "#*\\ \t\r\n") {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil {
		return false
	}
	switch u.Scheme {
	case "https":
		return u.Host != ""
	case "http":
		return IsLoopback(u.Hostname()) || u.Hostname() == "localhost"
	default:
		return strings.Contains(u.Scheme, ".")
	}
}

// apply valida e copia os campos editáveis. Devolve o código de erro, ou 0.
func (b AppBody) Apply(app *tables.OAuthApp) int {
	if b.Name != nil {
		app.Name = strings.TrimSpace(*b.Name)
	}
	if app.Name == "" || utf8.RuneCountInString(app.Name) > 50 {
		return api_errors.MissingArgs
	}
	if b.Description != nil {
		app.Description = strings.TrimSpace(*b.Description)
		if utf8.RuneCountInString(app.Description) > 500 {
			return api_errors.MissingArgs
		}
	}
	if b.Website != nil {
		app.Website = strings.TrimSpace(*b.Website)
		if app.Website != "" {
			u, err := url.Parse(app.Website)
			if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || len(app.Website) > 500 {
				return api_errors.MissingArgs
			}
		}
	}
	if b.RedirectURIs != nil {
		app.RedirectURIs = tables.StringArray(*b.RedirectURIs)
	}
	if len(app.RedirectURIs) == 0 || len(app.RedirectURIs) > MaxRedirectURIs {
		return AppInvalidRedirect
	}
	for _, uri := range app.RedirectURIs {
		if !ValidRedirectURI(uri) {
			return AppInvalidRedirect
		}
	}
	return 0
}

// ownApp carrega o app :id da conta logada, travando a linha.
func OwnApp(c *gin.Context, tx *gorm.DB) (*tables.OAuthApp, error) {
	user, err := shared.AuthUser(c, tx)
	if err != nil {
		return nil, err
	}
	var app tables.OAuthApp
	id, ok := ParseID(c.Param("id"))
	if ok {
		found, err := db_helpers.LockOwnOAuthApp(id, user.ID, tx)
		if err != nil {
			return nil, err
		}
		app = *found
	}
	if app.ID == 0 {
		return nil, shared.Err(http.StatusNotFound, AppNotFound)
	}
	return &app, nil
}

func FormatID(id uint64) string { return strconv.FormatUint(id, 10) }

func ParseID(s string) (uint64, bool) {
	id, err := strconv.ParseUint(s, 10, 64)
	return id, err == nil && id != 0
}

// strangerID representa esse visitante: nenhum perfil tem esse ID, logo ele não é membro, não tem
// cargos além de convidado, não bloqueou ninguém e não é da equipe da plataforma.
const StrangerID uint64 = 1<<63 - 1

func Bearer(c *gin.Context, scope string, tx *gorm.DB) (*tables.OAuthToken, bool) {
	kind, value, _ := strings.Cut(c.GetHeader("Authorization"), " ")
	if !strings.EqualFold(kind, "Bearer") || value == "" {
		c.Header("WWW-Authenticate", `Bearer realm="hauz"`)
		c.Status(http.StatusUnauthorized)
		return nil, false
	}
	t, err := db_helpers.GetOAuthAccessToken(value, tx)
	if err != nil {
		OAuthFail(c, http.StatusInternalServerError, "server_error")
		return nil, false
	}
	if t == nil {
		c.Header("WWW-Authenticate", `Bearer realm="hauz", error="invalid_token"`)
		OAuthFail(c, http.StatusUnauthorized, "invalid_token")
		return nil, false
	}
	if !db_helpers.HasScope(t.Scope, scope) {
		c.Header("WWW-Authenticate", `Bearer realm="hauz", error="insufficient_scope", scope="`+scope+`"`)
		OAuthFail(c, http.StatusForbidden, "insufficient_scope")
		return nil, false
	}
	c.Header("Cache-Control", "no-store")
	return t, true
}

// memberCommunities: comunidades não privadas (públicas ou só para logados) e não suspensas em que
// a conta é membro ativo. name vazio: todas.
func MemberCommunities(userID uint64, name string, tx *gorm.DB) ([]tables.Community, error) {
	all, err := db_helpers.ListMemberCommunitiesForOAuth(userID, name, tx)
	if err != nil {
		return nil, err
	}
	out := all[:0]
	for _, community := range all {
		if !community.IsSuspended() {
			out = append(out, community)
		}
	}
	return out, nil
}

// publicForums: canais de fórum que o cargo de convidado vê.
func PublicForums(community *tables.Community, tx *gorm.DB) ([]*tables.CommunityChannel, error) {
	channels, err := db_helpers.ListCommunityChannels(community, &tables.CommunityMember{CommunityID: community.ID, ProfileID: StrangerID}, tx)
	if err != nil {
		return nil, err
	}
	out := channels[:0]
	for _, ch := range channels {
		if ch.Type == db_enums.CommunityChannelTypeForum && db_helpers.ProfileHasPermissionCommunity(ch.Permissions, db_enums.CommunityPermViewChannels) {
			out = append(out, ch)
		}
	}
	return out, nil
}

func EnvOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func Issuer() string {
	return strings.TrimRight(EnvOr("OAUTH2_ISSUER", "https://"+os.Getenv("DOMAIN")), "/")
}

// oauthFail responde no formato da RFC 6749 (5.2), não no formato de erro do resto da API.
func OAuthFail(c *gin.Context, status int, code string) {
	c.Header("Cache-Control", "no-store")
	c.JSON(status, gin.H{"error": code})
}
