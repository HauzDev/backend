package user_me_otp

import "github.com/gin-gonic/gin"

const (
	verifyInvalidReq  = 1001 // req_id inválido, expirado, já usado ou de outra conta
	verifyInvalidCode = 1002 // Código incorreto (após 5 erros o req_id é descartado)
	otpNotEnabled     = 1001
	wrongPassword     = 1003 // Senha incorreta (em /otp/renew)
)

// Chave do gin.Context com o segredo confirmado em /otp/verify (para me.otp_enable).
const (
	otpConfirmedSecretKey = "otp_confirmed_secret"
	recoveryCodesKey      = "otp_recovery_codes"
	recoverySeedKey       = "otp_recovery_seed"
)

func OtpR(me *gin.RouterGroup) {
	g := me.Group("/otp")
	g.DELETE("", disableOTP)
	g.POST("/renew", renewOTP)
	g.POST("/verify", verifyOTP)
	g.GET("/recovery-codes", recoveryCodesStatus)
	g.POST("/recovery-codes", resetRecoveryCodes)
}
