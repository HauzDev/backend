package extra

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Captcha com Cloudflare Turnstile. Desativado enquanto TURNSTILE_SECRET_KEY não estiver definido.
const turnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

func CaptchaEnabled() bool {
	return os.Getenv("TURNSTILE_SECRET_KEY") != ""
}

var captchaClient = &http.Client{Timeout: 10 * time.Second}

func CaptchaVerify(token string, remoteIP string) bool {
	secret := os.Getenv("TURNSTILE_SECRET_KEY")
	if secret == "" {
		return true
	}
	token = strings.TrimSpace(token)
	if token == "" || len(token) > 2048 {
		return false
	}
	form := url.Values{}
	form.Set("secret", secret)
	form.Set("response", token)
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	resp, err := captchaClient.PostForm(turnstileVerifyURL, form)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var out struct {
		Success bool `json:"success"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return false
	}
	return out.Success
}
