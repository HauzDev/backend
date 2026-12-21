package extra

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// Captcha do app Android com a Google Play Integrity API (no lugar do Turnstile, que é só para navegador).
// Configuração:
//
//	PLAY_INTEGRITY_CREDENTIALS  JSON da conta de serviço (ou caminho do arquivo) com acesso à Play Integrity API
//	PLAY_INTEGRITY_PACKAGE      Pacote do app (padrão: dev.hauz.mobile)
//
// O app pede o token com nonce = base64url(sha256(req_id)); assim o token só vale para aquele req_id.
const (
	integrityScope    = "https://www.googleapis.com/auth/playintegrity"
	integrityTokenURL = "https://oauth2.googleapis.com/token"
	integrityMaxAge   = 5 * time.Minute
)

type integrityAccount struct {
	Email    string `json:"client_email"`
	Key      string `json:"private_key"`
	TokenURI string `json:"token_uri"`
}

func integrityCredentials() (*integrityAccount, bool) {
	raw := strings.TrimSpace(os.Getenv("PLAY_INTEGRITY_CREDENTIALS"))
	if raw == "" {
		return nil, false
	}
	if !strings.HasPrefix(raw, "{") {
		data, err := os.ReadFile(raw)
		if err != nil {
			return nil, false
		}
		raw = string(data)
	}
	var account integrityAccount
	if json.Unmarshal([]byte(raw), &account) != nil || account.Email == "" || account.Key == "" {
		return nil, false
	}
	if account.TokenURI == "" {
		account.TokenURI = integrityTokenURL
	}
	return &account, true
}

// IntegrityEnabled diz se o servidor sabe verificar tokens do Play Integrity.
func IntegrityEnabled() bool {
	_, ok := integrityCredentials()
	return ok
}

func integrityPackage() string {
	if p := os.Getenv("PLAY_INTEGRITY_PACKAGE"); p != "" {
		return p
	}
	return "dev.hauz.mobile"
}

// IntegrityNonce é o nonce que o app deve usar para o req_id.
func IntegrityNonce(reqID string) string {
	sum := sha256.Sum256([]byte(reqID))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

var integrityAuth struct {
	sync.Mutex
	token   string
	expires time.Time
}

func b64(data []byte) string { return base64.RawURLEncoding.EncodeToString(data) }

func integrityAccessToken(account *integrityAccount) (string, bool) {
	integrityAuth.Lock()
	defer integrityAuth.Unlock()
	if integrityAuth.token != "" && time.Now().Before(integrityAuth.expires) {
		return integrityAuth.token, true
	}
	block, _ := pem.Decode([]byte(account.Key))
	if block == nil {
		return "", false
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", false
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return "", false
	}
	now := time.Now()
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	claims, _ := json.Marshal(map[string]any{"iss": account.Email, "scope": integrityScope, "aud": account.TokenURI, "iat": now.Unix(), "exp": now.Add(time.Hour).Unix()})
	signing := b64(header) + "." + b64(claims)
	digest := sha256.Sum256([]byte(signing))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", false
	}
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {signing + "." + b64(signature)}}
	resp, err := captchaClient.PostForm(account.TokenURI, form)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&out) != nil || out.AccessToken == "" {
		return "", false
	}
	integrityAuth.token = out.AccessToken
	integrityAuth.expires = now.Add(time.Duration(out.ExpiresIn)*time.Second - time.Minute)
	return out.AccessToken, true
}

type integrityVerdict struct {
	TokenPayloadExternal struct {
		RequestDetails struct {
			RequestPackageName string `json:"requestPackageName"`
			Nonce              string `json:"nonce"`
			TimestampMillis    string `json:"timestampMillis"`
		} `json:"requestDetails"`
		AppIntegrity struct {
			AppRecognitionVerdict string `json:"appRecognitionVerdict"`
			PackageName           string `json:"packageName"`
		} `json:"appIntegrity"`
		DeviceIntegrity struct {
			DeviceRecognitionVerdict []string `json:"deviceRecognitionVerdict"`
		} `json:"deviceIntegrity"`
	} `json:"tokenPayloadExternal"`
}

// IntegrityVerify decodifica o token no Google e confere pacote, nonce, idade, app e dispositivo.
// Fora de produção (PROD=false) sem PLAY_INTEGRITY_CREDENTIALS a verificação fica desativada e todo token vale.
func IntegrityVerify(token, reqID string) bool {
	account, ok := integrityCredentials()
	if !ok && !IsProduction {
		return reqID != ""
	}
	token = strings.TrimSpace(token)
	if !ok || token == "" || len(token) > 16384 || reqID == "" {
		return false
	}
	access, ok := integrityAccessToken(account)
	if !ok {
		return false
	}
	pkg := integrityPackage()
	body, _ := json.Marshal(map[string]string{"integrity_token": token})
	req, err := http.NewRequest(http.MethodPost, "https://playintegrity.googleapis.com/v1/"+url.PathEscape(pkg)+":decodeIntegrityToken", bytes.NewReader(body))
	if err != nil {
		return false
	}
	req.Header.Set("Authorization", "Bearer "+access)
	req.Header.Set("Content-Type", "application/json")
	resp, err := captchaClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var out integrityVerdict
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&out) != nil {
		return false
	}
	p := out.TokenPayloadExternal
	if p.RequestDetails.RequestPackageName != pkg || p.AppIntegrity.PackageName != pkg ||
		p.RequestDetails.Nonce != IntegrityNonce(reqID) || p.AppIntegrity.AppRecognitionVerdict != "PLAY_RECOGNIZED" {
		return false
	}
	var millis int64
	if err := json.Unmarshal([]byte(p.RequestDetails.TimestampMillis), &millis); err != nil {
		return false
	}
	if age := time.Since(time.UnixMilli(millis)); age < -time.Minute || age > integrityMaxAge {
		return false
	}
	for _, verdict := range p.DeviceIntegrity.DeviceRecognitionVerdict {
		if verdict == "MEETS_DEVICE_INTEGRITY" {
			return true
		}
	}
	return false
}
