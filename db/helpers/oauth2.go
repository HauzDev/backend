package db_helpers

import (
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
)

// Escopos que um app pode pedir. Nenhum deles dá acesso a comunidades privadas, canais que um
// visitante logado não veja, mensagens diretas ou a qualquer escrita.
const (
	ScopeIdentify    = "identify"    // ID único da conta; sempre incluído
	ScopeProfile     = "profile"     // perfil público
	ScopeEmail       = "email"       // e-mail da conta
	ScopeCommunities = "communities" // comunidades não privadas da conta, seus canais públicos e as postagens deles
)

// OAuthScopes lista os escopos na ordem canônica.
var OAuthScopes = []string{ScopeIdentify, ScopeProfile, ScopeEmail, ScopeCommunities}

const (
	OAuthCodeTTL    = 5 * time.Minute
	OAuthAccessTTL  = time.Hour
	OAuthRefreshTTL = 90 * 24 * time.Hour

	OAuthAccess  = "access"
	OAuthRefresh = "refresh"
)

// ParseScopes valida "a b c" e devolve a forma canônica, sempre com identify. Vazio é inválido.
func ParseScopes(raw string) (string, bool) {
	asked := strings.Fields(raw)
	if len(asked) == 0 {
		return "", false
	}
	for _, s := range asked {
		if !slices.Contains(OAuthScopes, s) {
			return "", false
		}
	}
	out := []string{}
	for _, s := range OAuthScopes {
		if s == ScopeIdentify || slices.Contains(asked, s) {
			out = append(out, s)
		}
	}
	return strings.Join(out, " "), true
}

func HasScope(scopes, scope string) bool {
	return slices.Contains(strings.Fields(scopes), scope)
}

// GetOAuthApp devolve o app pelo client_id se ele estiver ativo (não apagado, dono existente e
// sem suspensão), ou nil.
func GetOAuthApp(id uint64, tx *gorm.DB) (*_db.OAuthApp, error) {
	var app _db.OAuthApp
	if err := tx.Where("id = ? AND deleted_at IS NULL AND owner_id IS NOT NULL", id).Limit(1).Find(&app).Error; err != nil {
		return nil, err
	}
	if app.ID == 0 {
		return nil, nil
	}
	banned, err := IsAccountBanned(*app.OwnerID, tx)
	if err != nil || banned {
		return nil, err
	}
	return &app, nil
}

// LockOAuthGrant trava a autorização até o fim da transação, para que uma revogação concorrente
// não deixe passar tokens novos. false: a conta não autoriza (mais) o app.
func LockOAuthGrant(userID, appID uint64, tx *gorm.DB) (bool, error) {
	var grant _db.OAuthGrant
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ? AND app_id = ?", userID, appID).Limit(1).Find(&grant).Error
	return grant.UserID != 0, err
}

// SaveOAuthGrant soma os escopos aos que a conta já tinha dado ao app.
func SaveOAuthGrant(userID, appID uint64, scope string, tx *gorm.DB) error {
	var old _db.OAuthGrant
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ? AND app_id = ?", userID, appID).Limit(1).Find(&old).Error
	if err != nil {
		return err
	}
	scope, _ = ParseScopes(old.Scope + " " + scope)
	grant := _db.OAuthGrant{UserID: userID, AppID: appID, Scope: scope, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	return tx.Omit("User", "App").Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "app_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"scope", "updated_at"}),
	}).Create(&grant).Error
}

// RevokeOAuthGrant remove a autorização e tudo o que foi emitido com ela. userID 0: de todas as
// contas (app apagado). Precisa rodar numa transação.
func RevokeOAuthGrant(userID, appID uint64, tx *gorm.DB) error {
	// A autorização sai primeiro: é ela que LockOAuthGrant trava.
	for _, model := range []any{&_db.OAuthGrant{}, &_db.OAuthCode{}, &_db.OAuthToken{}} {
		q := tx.Where("app_id = ?", appID)
		if userID != 0 {
			q = q.Where("user_id = ?", userID)
		}
		if err := q.Delete(model).Error; err != nil {
			return err
		}
	}
	return nil
}

// RevokeOAuthFamily invalida todos os tokens nascidos do mesmo código.
func RevokeOAuthFamily(familyID uint64, tx *gorm.DB) error {
	return tx.Model(&_db.OAuthToken{}).Where("family_id = ? AND revoked_at IS NULL", familyID).Update("revoked_at", time.Now()).Error
}

// NewOAuthSecret gera um segredo com o prefixo dado e o hash que vai para o banco.
func NewOAuthSecret(prefix string) (value, hash string, err error) {
	s, err := extra.GenString(43)
	if err != nil {
		return "", "", err
	}
	return prefix + s, extra.Sha256(prefix + s), nil
}

// IssueOAuthTokens cria um par access/refresh. accessScope pode ser menor que o do refresh.
func IssueOAuthTokens(familyID, userID, appID uint64, accessScope, refreshScope string, tx *gorm.DB) (access, refresh string, err error) {
	// Aproveita para limpar o que já venceu desta autorização.
	for _, model := range []any{&_db.OAuthCode{}, &_db.OAuthToken{}} {
		if err := tx.Where("user_id = ? AND app_id = ? AND expires_at < now()", userID, appID).Delete(model).Error; err != nil {
			return "", "", err
		}
	}
	issue := func(prefix, kind, scope string, ttl time.Duration) (string, error) {
		value, hash, err := NewOAuthSecret(prefix)
		if err != nil {
			return "", err
		}
		return value, tx.Omit("User", "App").Create(&_db.OAuthToken{
			Hash: hash, Kind: kind, FamilyID: familyID, UserID: userID, AppID: appID, Scope: scope,
			ExpiresAt: time.Now().Add(ttl), CreatedAt: time.Now(),
		}).Error
	}
	if access, err = issue("hauz_at_", OAuthAccess, accessScope, OAuthAccessTTL); err != nil {
		return "", "", err
	}
	refresh, err = issue("hauz_rt_", OAuthRefresh, refreshScope, OAuthRefreshTTL)
	return access, refresh, err
}

// GetOAuthAccessToken devolve o token se ele, o app e a conta ainda valem, ou nil.
func GetOAuthAccessToken(value string, tx *gorm.DB) (*_db.OAuthToken, error) {
	var t _db.OAuthToken
	err := tx.Where("hash = ? AND kind = ? AND revoked_at IS NULL AND expires_at > now()", extra.Sha256(value), OAuthAccess).Limit(1).Find(&t).Error
	if err != nil || t.Hash == "" {
		return nil, err
	}
	if app, err := GetOAuthApp(t.AppID, tx); err != nil || app == nil {
		return nil, err
	}
	if code, err := LoginBlock(t.UserID, tx); err != nil || code != 0 {
		return nil, err
	}
	return &t, nil
}
