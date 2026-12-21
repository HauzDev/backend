package extra

import (
	"errors"
	"os"
	"strings"
)

var IsProduction = false

// SetupProductionMode: produção é o padrão; só PROD=false (desenvolvimento) a desliga.
func SetupProductionMode() {
	IsProduction = os.Getenv("PROD") != "false"
}

// EmailVerificationRequired: ligada por padrão; só EMAIL_VERIFICATION_REQUIRED=false a desliga.
func EmailVerificationRequired() bool {
	return os.Getenv("EMAIL_VERIFICATION_REQUIRED") != "false"
}

// CheckProductionConfig recusa subir em produção sem o que as proteções precisam.
func CheckProductionConfig() error {
	if !IsProduction {
		return nil
	}
	var missing []string
	required := []string{"TURNSTILE_SECRET_KEY", "SECRETS_KEY"}
	if EmailVerificationRequired() {
		required = append(required, "RESEND_API_KEY", "EMAIL_FROM", "EMAIL_VERIFY_URL")
	}
	for _, name := range required {
		if os.Getenv(name) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return errors.New("variáveis obrigatórias em produção não definidas: " + strings.Join(missing, ", ") + " (em desenvolvimento, use PROD=false)")
	}
	if _, err := secretsAEAD(); err != nil {
		return err
	}
	return nil
}

// TrustedProxies lê TRUSTED_PROXIES (IPs ou CIDRs separados por vírgula).
func TrustedProxies() []string {
	out := []string{}
	for _, p := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
