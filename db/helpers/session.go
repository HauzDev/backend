package db_helpers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/errorz"
)

func GenerateSession(user *_db.User, data *gorm.DB, c *gin.Context) (*string, error) {
	return GenerateSessionWithPasskey(user, nil, data, c)
}

// GenerateSessionWithPasskey cria uma sessão ligada à passkey usada (apagar a passkey encerra a sessão).
func GenerateSessionWithPasskey(user *_db.User, passkeyID *uint64, data *gorm.DB, c *gin.Context) (*string, error) {
	db := getWriteDB(data)

	var session_token, err = extra.GenString(32)
	if err != nil || user == nil || user.ID == 0 {
		return nil, err
	}
	var session = _db.Session{
		UserID:    user.ID,
		PasskeyID: passkeyID,
		Token:     extra.Sha256(session_token),
		ExpiresAt: time.Now().Add(time.Duration(extra.SessionDuration) * time.Second),
		UserAgent: c.Request.UserAgent(),
		SessionIP: c.ClientIP(),
		LastUsed:  time.Now(),
		CreatedAt: time.Now(),
	}
	err = db.Create(&session).Error
	if err != nil {
		return nil, err
	}

	var token = extra.GetSessionToken(user.ID, session.ID, session_token)

	return &token, nil
}

func GetUserSession(userid uint64, sessionid uint64, token string, data *gorm.DB) (*_db.Session, error) {
	db := getReadDB(data)
	var session _db.Session
	err := db.Where("id = ? AND user_id = ? AND token = ? AND expires_at > now()", sessionid, userid, extra.Sha256(token)).First(&session).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func GetUserBySession(userid uint64, sessionid uint64, token string, data *gorm.DB) (*_db.User, error) {
	db := getReadDB(data)
	var session, err = GetUserSession(userid, sessionid, token, db)
	if err != nil || session == nil || session.ID == 0 {
		return nil, err
	}
	var user _db.User
	err = db.Where("id = ?", userid).First(&user).Error
	if err != nil {
		return nil, err
	}
	// Conta suspensa ou banida: a sessão deixa de valer.
	if banned, err := IsAccountBanned(user.ID, db); err != nil || banned {
		return nil, err
	}
	return &user, nil
}

func GetAuthedUserFromContext(c *gin.Context, data *gorm.DB) (*_db.User, error) {
	// App: "App [ID].[Segredo]" no cookie ou cabeçalho Authorization. Não passa pela regra dos termos.
	if app := extra.AppTokenByCtx(c); app != nil {
		return GetUserByAppToken(app, data)
	}
	var session, err = extra.SessionByCtx(c)
	if err != nil {
		return nil, err
	}
	if session == nil || session.UserId == nil || session.Id == 0 || session.Type != extra.SessionTokenTypeUser {
		return nil, nil
	}
	user, err := GetUserBySession(*session.UserId, session.Id, session.Token, data)
	// Sessão apagada ou expirada é o mesmo que não estar logado.
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	// Quem não aceitou a versão atual dos termos fica travado: só vê a própria conta, aceita, sai ou apaga.
	if err == nil && user != nil && user.TermsVersion != _db.CurrentTermsVersion && !allowedWithoutTerms(c) {
		return nil, &errorz.TypedTxErr{Status: http.StatusForbidden, Code: api_errors.TermsRequired}
	}
	return user, err
}

// allowedWithoutTerms: as rotas que funcionam antes do aceite.
func allowedWithoutTerms(c *gin.Context) bool {
	path := c.FullPath()
	switch c.Request.Method {
	case http.MethodGet, http.MethodDelete:
		return strings.HasSuffix(path, "/user/me")
	case http.MethodPost:
		return strings.HasSuffix(path, "/user/me/terms") || strings.HasSuffix(path, "/user/account/logout")
	}
	return false
}
