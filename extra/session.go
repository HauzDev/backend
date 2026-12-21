package extra

import (
	"encoding/base64"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Duração: 2 anos
var SessionDuration = 2 /*Anos*/ * 360 /* Dias em um ano comercial */ * 24 /*Horas em 1 dia*/ * 3600 /*Segundos em 1 hora*/

func GetSessionToken(userID uint64, sessionID uint64, sessionToken string) string {

	var id = base64.RawStdEncoding.EncodeToString([]byte(strconv.FormatUint(userID, 10)))
	var session_id_b = base64.RawStdEncoding.EncodeToString([]byte(strconv.FormatUint(sessionID, 10)))
	var session_token_b = base64.RawStdEncoding.EncodeToString([]byte(sessionToken))
	return "User " + id + "." + session_id_b + "." + session_token_b
}

type SessionTokenType string

const (
	SessionTokenTypeUser SessionTokenType = "User"
)

type SessionToken struct {
	Type   SessionTokenType
	Id     uint64
	Token  string
	UserId *uint64
}

func ParseSessionToken(token string) (*SessionToken, error) {
	var TokenSplit = strings.Split(token, " ")
	if len(TokenSplit) != 2 {
		return nil, nil
	}
	var TokenType = strings.TrimSpace(TokenSplit[0])
	if TokenType == string(SessionTokenTypeUser) {
		var TokenParts = strings.Split(TokenSplit[1], ".")
		if len(TokenParts) != 3 {
			return nil, nil
		}
		userIdDecoded, err := base64.RawStdEncoding.DecodeString(TokenParts[0])
		if err != nil {
			return nil, err
		}
		sessionIdDecoded, err := base64.RawStdEncoding.DecodeString(TokenParts[1])
		if err != nil {
			return nil, err
		}
		sessionTokenDecoded, err := base64.RawStdEncoding.DecodeString(TokenParts[2])
		if err != nil {
			return nil, err
		}

		userId, err := strconv.ParseUint(string(userIdDecoded), 10, 64)
		if err != nil {
			return nil, err
		}
		sessionId, err := strconv.ParseUint(string(sessionIdDecoded), 10, 64)
		if err != nil {
			return nil, err
		}

		return &SessionToken{
			Type:   SessionTokenType(TokenType),
			Id:     sessionId,
			Token:  string(sessionTokenDecoded),
			UserId: &userId,
		}, nil
	}
	return nil, nil
}

func SessionByCtx(c *gin.Context) (*SessionToken, error) {
	cookie, err := c.Cookie("token")
	if err != nil || cookie == "" {
		return nil, nil
	}
	session, err := ParseSessionToken(cookie)
	if err != nil {
		return nil, err
	}
	if session == nil || session.UserId == nil {
		return nil, nil
	}
	return session, nil
}

// AppToken é o token de um app: "App [ID].[Segredo]", no cookie ou cabeçalho Authorization.
type AppToken struct {
	ID     uint64
	Secret string
}

// AppTokenString monta o token entregue ao dono do app (mostrado uma única vez).
func AppTokenString(appID uint64, secret string) string {
	return "App " + strconv.FormatUint(appID, 10) + "." + secret
}

// ParseAppToken lê "App [ID].[Segredo]"; nil se não for um token de app.
func ParseAppToken(raw string) *AppToken {
	rest, ok := strings.CutPrefix(strings.TrimSpace(raw), "App ")
	if !ok || len(rest) > 256 {
		return nil
	}
	idPart, secret, ok := strings.Cut(rest, ".")
	if !ok || secret == "" {
		return nil
	}
	id, err := strconv.ParseUint(idPart, 10, 64)
	if err != nil || id == 0 {
		return nil
	}
	return &AppToken{ID: id, Secret: secret}
}

// AppTokenByCtx devolve o token de app da requisição (cookie Authorization, ou o cabeçalho de mesmo nome).
func AppTokenByCtx(c *gin.Context) *AppToken {
	raw, err := c.Cookie("Authorization")
	if err != nil || raw == "" {
		raw = c.GetHeader("Authorization")
	}
	if raw == "" {
		return nil
	}
	return ParseAppToken(raw)
}
