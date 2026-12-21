package extra

import (
	"crypto/rand"
	"math/big"
	"strings"
)

// Códigos de recuperação do OTP: RecoveryCodeCount códigos "xxxxxx-xxxxxx", sem caracteres ambíguos.
// No banco fica só sha256(seed + " " + código), com a seed do usuário.
const (
	RecoveryCodeCount = 12
	recoveryAlphabet  = "abcdefghjkmnpqrstuvwxyz23456789"
	recoveryHalf      = 6
)

func randomRecoveryChars(n int) (string, error) {
	out := make([]byte, n)
	max := big.NewInt(int64(len(recoveryAlphabet)))
	for i := range out {
		v, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		out[i] = recoveryAlphabet[v.Int64()]
	}
	return string(out), nil
}

// RecoveryCodesGenerate cria uma seed nova e RecoveryCodeCount códigos distintos.
func RecoveryCodesGenerate() (seed string, codes []string, err error) {
	if seed, err = GenString(32); err != nil {
		return "", nil, err
	}
	seen := map[string]bool{}
	for len(codes) < RecoveryCodeCount {
		a, err := randomRecoveryChars(recoveryHalf)
		if err != nil {
			return "", nil, err
		}
		b, err := randomRecoveryChars(recoveryHalf)
		if err != nil {
			return "", nil, err
		}
		code := a + "-" + b
		if !seen[code] {
			seen[code] = true
			codes = append(codes, code)
		}
	}
	return seed, codes, nil
}

// RecoveryCodeNormalize aceita maiúsculas, espaços e a falta do hífen. "" se não tiver o formato certo.
func RecoveryCodeNormalize(code string) string {
	code = strings.ToLower(code)
	code = strings.NewReplacer("-", "", " ", "").Replace(code)
	if len(code) != recoveryHalf*2 {
		return ""
	}
	for _, r := range code {
		if !strings.ContainsRune(recoveryAlphabet, r) {
			return ""
		}
	}
	return code[:recoveryHalf] + "-" + code[recoveryHalf:]
}

// RecoveryCodeHash devolve sha256(seed + " " + código) do código já normalizado.
func RecoveryCodeHash(seed, code string) string {
	return Sha256(seed + " " + code)
}
