package pending

import (
	"strconv"
	"time"

	"hauz.dev/api/extra"
)

// O limite por req_id não basta contra força bruta: quem tem a senha pede um req_id novo a cada
// MaxAttempts erros. Este limite vale por conta, somando todos os req_id.
const (
	MaxOTPAttempts = 10
	otpWindow      = time.Hour
)

func otpKey(userID uint64) string {
	return keyPrefix + "otp_attempts:" + strconv.FormatUint(userID, 10)
}

// OTPAttempt conta uma tentativa de código da conta e diz se ela ainda pode ser avaliada.
func OTPAttempt(userID uint64) (bool, error) {
	cx, cancel := ctx()
	defer cancel()
	p := extra.Redis().TxPipeline()
	n := p.Incr(cx, otpKey(userID))
	p.ExpireNX(cx, otpKey(userID), otpWindow)
	if _, err := p.Exec(cx); err != nil {
		return false, err
	}
	return n.Val() <= MaxOTPAttempts, nil
}

// ClearOTPAttempts zera a contagem após um código correto.
func ClearOTPAttempts(userID uint64) {
	cx, cancel := ctx()
	defer cancel()
	extra.Redis().Del(cx, otpKey(userID))
}
