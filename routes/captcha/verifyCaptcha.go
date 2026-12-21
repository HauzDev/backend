package captcha_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

const (
	captchaInvalidReq   = 1001 // req_id inválido, expirado ou já usado
	captchaInvalidToken = 1002 // Captcha não resolvido (após 5 erros o req_id é descartado)
)

type captchaBody struct {
	ReqID string `json:"req_id" binding:"required"`
	Token string `json:"token" binding:"required"` // Resposta do widget Turnstile (cf-turnstile-response) ou token do Play Integrity
	// Provider: vazio/"turnstile" (site) ou "play_integrity" (app Android; nonce = base64url(sha256(req_id))).
	Provider string `json:"provider"`
}

// POST /v1/captcha/verify
// Conclui a requisição que respondeu erro 2. A resposta é a da requisição original.
func verifyCaptcha(c *gin.Context) {
	var body captchaBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	req, err := pending.Get(body.ReqID, pending.MethodCaptcha)
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	if req == nil || req.Action == "" {
		shared.Fail(c, http.StatusBadRequest, captchaInvalidReq)
		return
	}
	var solved bool
	if body.Provider == "play_integrity" {
		solved = extra.IntegrityVerify(body.Token, body.ReqID)
	} else {
		solved = extra.CaptchaVerify(body.Token, c.ClientIP())
	}
	if !solved {
		pending.Fail(body.ReqID)
		shared.Fail(c, http.StatusBadRequest, captchaInvalidToken)
		return
	}
	taken, err := pending.Take(body.ReqID)
	if err != nil || taken == nil {
		shared.Fail(c, http.StatusBadRequest, captchaInvalidReq)
		return
	}
	if !taken.Run(c, pending.Verified{Method: pending.MethodCaptcha}) {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
	}
}
