package oauth2_routes_group

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	oauth2common "hauz.dev/api/routes/oauth2/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/routes/shared"
)

const (
	authorizeUnknownClient = 1001 // client_id inexistente ou app desativado
	authorizeBadRedirect   = 1002 // redirect_uri não cadastrada
)

// S256 em base64url sem padding tem sempre 43 caracteres.
var challengeRegex = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

type authorizeParams struct {
	ResponseType        string `json:"response_type" form:"response_type"`
	ClientID            string `json:"client_id" form:"client_id"`
	RedirectURI         string `json:"redirect_uri" form:"redirect_uri"`
	Scope               string `json:"scope" form:"scope"`
	State               string `json:"state" form:"state"`
	CodeChallenge       string `json:"code_challenge" form:"code_challenge"`
	CodeChallengeMethod string `json:"code_challenge_method" form:"code_challenge_method"`
}

// matchRedirect compara texto a texto. Só em IPs de loopback a porta pode variar (RFC 8252, 7.3).
func matchRedirect(registered []string, asked string) bool {
	for _, r := range registered {
		if r == asked {
			return true
		}
		a, errA := url.Parse(asked)
		b, errB := url.Parse(r)
		if errA == nil && errB == nil && a.Scheme == "http" && oauth2common.IsLoopback(a.Hostname()) &&
			a.Hostname() == b.Hostname() && oauth2common.ValidRedirectURI(asked) {
			a.Host, b.Host = a.Hostname(), b.Hostname()
			if a.String() == b.String() {
				return true
			}
		}
	}
	return false
}

// redirectBack acrescenta a resposta à redirect_uri, com state e iss (RFC 9207).
func redirectBack(uri, state string, values url.Values) string {
	u, err := url.Parse(uri) // já validada no cadastro
	if err != nil {
		return ""
	}
	q := u.Query()
	for k := range values {
		q.Set(k, values.Get(k))
	}
	if state != "" {
		q.Set("state", state)
	}
	q.Set("iss", oauth2common.Issuer())
	u.RawQuery = q.Encode()
	return u.String()
}

type authorization struct {
	app      *tables.OAuthApp
	redirect string
	scope    string
	oauthErr string // erro que volta para o app pela redirect_uri
}

// check valida o pedido. Erro em client_id ou redirect_uri nunca redireciona (RFC 6749, 4.1.2.1).
func (p authorizeParams) check(tx *gorm.DB) (*authorization, error) {
	var app *tables.OAuthApp
	if id, ok := oauth2common.ParseID(p.ClientID); ok {
		var err error
		if app, err = db_helpers.GetOAuthApp(id, tx); err != nil {
			return nil, err
		}
	}
	if app == nil {
		return nil, shared.Err(http.StatusBadRequest, authorizeUnknownClient)
	}
	a := &authorization{app: app, redirect: p.RedirectURI}
	if a.redirect == "" {
		if len(app.RedirectURIs) != 1 {
			return nil, shared.Err(http.StatusBadRequest, authorizeBadRedirect)
		}
		a.redirect = app.RedirectURIs[0]
	} else if !matchRedirect(app.RedirectURIs, a.redirect) {
		return nil, shared.Err(http.StatusBadRequest, authorizeBadRedirect)
	}
	var ok bool
	switch a.scope, ok = db_helpers.ParseScopes(p.Scope); {
	case p.ResponseType == "":
		a.oauthErr = "invalid_request"
	case p.ResponseType != "code":
		a.oauthErr = "unsupported_response_type"
	case !ok:
		a.oauthErr = "invalid_scope"
	case p.CodeChallengeMethod != "S256" || !challengeRegex.MatchString(p.CodeChallenge) || len(p.State) > 1024:
		a.oauthErr = "invalid_request" // PKCE com S256 é obrigatório
	}
	return a, nil
}

// publicApp é o que quem autoriza vê sobre o app.
func publicApp(app *tables.OAuthApp) gin.H {
	return gin.H{"client_id": oauth2common.FormatID(app.ID), "username": app.Username, "name": app.Name, "description": app.Description, "website": app.Website, "created_at": app.CreatedAt}
}

// repeated: parâmetros OAuth não podem vir duas vezes (RFC 6749, 3.1).
func repeated(values url.Values) bool {
	for _, v := range values {
		if len(v) > 1 {
			return true
		}
	}
	return false
}

var verifierRegex = regexp.MustCompile(`^[A-Za-z0-9._~-]{43,128}$`)

// form lê o corpo application/x-www-form-urlencoded, sem parâmetros repetidos.
func form(c *gin.Context) (url.Values, bool) {
	t, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if t != "application/x-www-form-urlencoded" || c.Request.ParseForm() != nil || repeated(c.Request.PostForm) {
		oauth2common.OAuthFail(c, http.StatusBadRequest, "invalid_request")
		return nil, false
	}
	return c.Request.PostForm, true
}

// client autentica o app: HTTP Basic ou client_id/client_secret no corpo. Apps públicos mandam só
// o client_id (o PKCE protege a troca).
func client(c *gin.Context, f url.Values) (*tables.OAuthApp, bool) {
	id, secret := f.Get("client_id"), f.Get("client_secret")
	user, pass, basic := c.Request.BasicAuth()
	if basic {
		u, errU := url.QueryUnescape(user)
		p, errP := url.QueryUnescape(pass)
		if errU != nil || errP != nil || secret != "" || (id != "" && id != u) {
			oauth2common.OAuthFail(c, http.StatusBadRequest, "invalid_request")
			return nil, false
		}
		id, secret = u, p
	}
	var app *tables.OAuthApp
	if n, ok := oauth2common.ParseID(id); ok {
		var err error
		if app, err = db_helpers.GetOAuthApp(n, db.GetReadDB()); err != nil {
			oauth2common.OAuthFail(c, http.StatusInternalServerError, "server_error")
			return nil, false
		}
	}
	valid := app != nil
	if valid && app.Confidential {
		valid = subtle.ConstantTimeCompare([]byte(extra.Sha256(secret)), []byte(app.SecretHash)) == 1
	} else if valid {
		valid = secret == ""
	}
	if !valid {
		if basic {
			c.Header("WWW-Authenticate", `Basic realm="hauz"`)
		}
		oauth2common.OAuthFail(c, http.StatusUnauthorized, "invalid_client")
		return nil, false
	}
	return app, true
}

type tokenResult struct {
	access, refresh, scope, err string
}

var invalidGrant = tokenResult{err: "invalid_grant"}

// usable: a conta ainda pode entrar e ainda autoriza o app (trava a autorização).
func usable(userID, appID uint64, tx *gorm.DB) (bool, error) {
	code, err := db_helpers.LoginBlock(userID, tx)
	if err != nil || code != 0 {
		return false, err
	}
	return db_helpers.LockOAuthGrant(userID, appID, tx)
}

func exchangeCode(app *tables.OAuthApp, f url.Values, tx *gorm.DB) (tokenResult, error) {
	verifier := f.Get("code_verifier")
	if f.Get("code") == "" || verifier == "" {
		return tokenResult{err: "invalid_request"}, nil
	}
	codeP, err := db_helpers.GetOAuthCodeByHash(extra.Sha256(f.Get("code")), app.ID, tx)
	code := *codeP
	if err != nil || code.Hash == "" {
		return invalidGrant, err
	}
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	// Confere o PKCE antes de tudo: quem só interceptou o código não consegue gastá-lo nem
	// derrubar os tokens do app.
	if !verifierRegex.MatchString(verifier) || subtle.ConstantTimeCompare([]byte(challenge), []byte(code.CodeChallenge)) != 1 ||
		f.Get("redirect_uri") != code.RedirectURI || time.Now().After(code.ExpiresAt) {
		return invalidGrant, nil
	}
	if ok, err := usable(code.UserID, app.ID, tx); err != nil || !ok {
		return invalidGrant, err
	}
	usedNow, err := db_helpers.UseOAuthCode(code.Hash, tx)
	if err != nil {
		return invalidGrant, err
	}
	if !usedNow {
		// Código usado duas vezes: derruba o que saiu dele (RFC 6749, 4.1.2).
		return invalidGrant, db_helpers.RevokeOAuthFamily(code.FamilyID, tx)
	}
	res := tokenResult{scope: code.Scope}
	res.access, res.refresh, err = db_helpers.IssueOAuthTokens(code.FamilyID, code.UserID, app.ID, code.Scope, code.Scope, tx)
	return res, err
}

func refreshToken(app *tables.OAuthApp, f url.Values, tx *gorm.DB) (tokenResult, error) {
	if f.Get("refresh_token") == "" {
		return tokenResult{err: "invalid_request"}, nil
	}
	oldP, err := db_helpers.GetOAuthRefreshToken(extra.Sha256(f.Get("refresh_token")), app.ID, tx)
	old := *oldP
	if err != nil || old.Hash == "" {
		return invalidGrant, err
	}
	if ok, err := usable(old.UserID, app.ID, tx); err != nil || !ok {
		return invalidGrant, err
	}
	scope := old.Scope
	if asked := f.Get("scope"); asked != "" {
		var ok bool
		if scope, ok = db_helpers.ParseScopes(asked); !ok {
			return tokenResult{err: "invalid_scope"}, nil
		}
		for _, s := range strings.Fields(scope) {
			if !db_helpers.HasScope(old.Scope, s) {
				return tokenResult{err: "invalid_scope"}, nil
			}
		}
	}
	usedNow, err := db_helpers.RevokeOAuthTokenOnce(old.Hash, tx)
	if err != nil {
		return invalidGrant, err
	}
	if !usedNow {
		// Refresh token já trocado: alguém o copiou. Derruba a família (RFC 9700, 4.14).
		return invalidGrant, db_helpers.RevokeOAuthFamily(old.FamilyID, tx)
	}
	res := tokenResult{scope: scope}
	res.access, res.refresh, err = db_helpers.IssueOAuthTokens(old.FamilyID, old.UserID, app.ID, scope, old.Scope, tx)
	return res, err
}
