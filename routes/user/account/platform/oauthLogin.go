package user_account_platform

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	user_account_common "hauz.dev/api/routes/user/account/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"

	. "hauz.dev/api/db"
	. "hauz.dev/api/extra/errorz"
)

const (
	oauthUnknownPlatform = 1001 // Plataforma não suportada ou não configurada
	oauthInvalidState    = 1002 // state ausente/diferente do cookie (expirado ou CSRF)
	oauthProviderError   = 1003 // A plataforma recusou o código ou não respondeu
	oauthNotLinked       = 1004 // Conta da plataforma não vinculada a nenhuma conta Hauz (faça login e repita para vincular)
	oauthAlreadyLinked   = 1005 // Conta da plataforma já vinculada a outra conta Hauz
)

type oauthProvider struct {
	AuthURL  string
	TokenURL string
	Scope    string
	// Busca o ID do usuário na plataforma.
	Identity func(token string) (id string, err error)
}

var oauthHTTP = &http.Client{Timeout: 10 * time.Second}

func oauthGetJSON(endpoint, token string, out interface{}) error {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := oauthHTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

var oauthProviders = map[string]oauthProvider{
	"github": {
		AuthURL:  "https://github.com/login/oauth/authorize",
		TokenURL: "https://github.com/login/oauth/access_token",
		Scope:    "read:user",
		Identity: func(token string) (string, error) {
			var u struct {
				ID int64 `json:"id"`
			}
			if err := oauthGetJSON("https://api.github.com/user", token, &u); err != nil {
				return "", err
			}
			if u.ID == 0 {
				return "", errors.New("id vazio")
			}
			return fmt.Sprint(u.ID), nil
		},
	},
	"google": {
		AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
		TokenURL: "https://oauth2.googleapis.com/token",
		Scope:    "openid",
		Identity: func(token string) (string, error) {
			var u struct {
				Sub string `json:"sub"`
			}
			if err := oauthGetJSON("https://openidconnect.googleapis.com/v1/userinfo", token, &u); err != nil {
				return "", err
			}
			if u.Sub == "" {
				return "", errors.New("sub vazio")
			}
			return u.Sub, nil
		},
	},
}

// Configuração: OAUTH_<PLATAFORMA>_CLIENT_ID, OAUTH_<PLATAFORMA>_CLIENT_SECRET, OAUTH_<PLATAFORMA>_REDIRECT_URL
func oauthConfig(platform string) (clientID, secret, redirect string, ok bool) {
	p := strings.ToUpper(platform)
	clientID = os.Getenv("OAUTH_" + p + "_CLIENT_ID")
	secret = os.Getenv("OAUTH_" + p + "_CLIENT_SECRET")
	redirect = os.Getenv("OAUTH_" + p + "_REDIRECT_URL")
	return clientID, secret, redirect, clientID != "" && secret != "" && redirect != ""
}

func oauthExchange(p oauthProvider, clientID, secret, redirect, code string) (string, error) {
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("client_secret", secret)
	form.Set("code", code)
	form.Set("redirect_uri", redirect)
	form.Set("grant_type", "authorization_code")
	req, err := http.NewRequest(http.MethodPost, p.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := oauthHTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return "", err
	}
	if out.AccessToken == "" {
		return "", errors.New("sem access_token")
	}
	return out.AccessToken, nil
}

// GET /v1/user/account/[plataforma]/login
// Sem ?code: redireciona (302) para a plataforma. Com ?code&state (volta da plataforma): faz login,
// ou vincula a conta da plataforma à conta logada.
func oauthLogin(c *gin.Context) {
	platform := strings.ToLower(c.Param("platform"))
	provider, known := oauthProviders[platform]
	clientID, secret, redirect, configured := oauthConfig(platform)
	if !known || !configured {
		shared.Fail(c, http.StatusNotFound, oauthUnknownPlatform)
		return
	}
	cookieName := "oauth_state_" + platform
	code := c.Query("code")
	if code == "" {
		state, err := extra.GenString(32)
		if err != nil {
			shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
			return
		}
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(cookieName, state, 600, "/", "", extra.IsProduction, true)
		q := url.Values{}
		q.Set("client_id", clientID)
		q.Set("redirect_uri", redirect)
		q.Set("response_type", "code")
		q.Set("scope", provider.Scope)
		q.Set("state", state)
		c.Redirect(http.StatusFound, provider.AuthURL+"?"+q.Encode())
		return
	}

	expected, err := c.Cookie(cookieName)
	if err != nil || expected == "" || subtle.ConstantTimeCompare([]byte(c.Query("state")), []byte(expected)) != 1 {
		shared.Fail(c, http.StatusBadRequest, oauthInvalidState)
		return
	}
	c.SetCookie(cookieName, "", -1, "/", "", extra.IsProduction, true)

	token, err := oauthExchange(provider, clientID, secret, redirect, code)
	if err != nil {
		shared.Fail(c, http.StatusBadGateway, oauthProviderError)
		return
	}
	providerID, err := provider.Identity(token)
	if err != nil {
		shared.Fail(c, http.StatusBadGateway, oauthProviderError)
		return
	}

	var loginUser *_db.User
	linkedNow := false
	notify := "" // e-mail da conta que acabou de ganhar um login novo
	err = GetWriteDB().Transaction(func(tx *gorm.DB) error {
		linkP, err := db_helpers.GetUserOAuthLink(platform, providerID, tx)
		if err != nil {
			return err
		}
		link := *linkP
		linked := link.UserID != 0

		current, _ := db_helpers.GetAuthedUserFromContext(c, tx)
		if current != nil && current.ID != 0 {
			// Logado: vincula a conta da plataforma à conta atual.
			if linked && link.UserID != current.ID {
				return &TypedTxErr{Status: http.StatusConflict, Code: oauthAlreadyLinked}
			}
			linkedNow = true
			if linked {
				return nil
			}
			notify = current.Email
			return db_helpers.CreateUserOAuthLink(current.ID, platform, providerID, tx)
		}

		if !linked {
			return &TypedTxErr{Status: http.StatusUnauthorized, Code: oauthNotLinked}
		}
		user, err := db_helpers.GetUserByID(link.UserID, tx)
		if err != nil || user == nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}
		loginUser = user
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	if notify != "" {
		go shared.SendSocialLinkNotice(notify, platform)
	}
	if linkedNow {
		c.JSON(http.StatusOK, gin.H{"success": true, "message_code": "OAUTH_LINKED", "message": "", "platform": platform})
		return
	}
	shared.WithSecondFactor(c, loginUser, false, GetWriteDB(), user_account_common.ActionFinishLogin, shared.UserPayload{UserID: loginUser.ID})
}
