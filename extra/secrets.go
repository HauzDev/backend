package extra

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"strings"
)

// Cifra em repouso (AES-256-GCM) de segredos que precisam ser recuperados. A chave vem de SECRETS_KEY
// (64 caracteres hex). Sem ela (só em desenvolvimento) o valor é guardado como está.
const secretPrefix = "enc:v1:"

func secretsAEAD() (cipher.AEAD, error) {
	key, err := hex.DecodeString(os.Getenv("SECRETS_KEY"))
	if err != nil || len(key) != 32 {
		return nil, errors.New("SECRETS_KEY precisa ter 64 caracteres hex")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// SecretEncrypted diz se o valor guardado já está cifrado.
func SecretEncrypted(stored string) bool { return strings.HasPrefix(stored, secretPrefix) }

// EncryptSecret prepara um segredo para ser gravado no banco.
func EncryptSecret(plain string) (string, error) {
	if os.Getenv("SECRETS_KEY") == "" && !IsProduction {
		return plain, nil
	}
	a, err := secretsAEAD()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, a.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return secretPrefix + base64.RawStdEncoding.EncodeToString(a.Seal(nonce, nonce, []byte(plain), nil)), nil
}

// DecryptSecret lê um segredo gravado; valores antigos, sem cifra, voltam como estão.
func DecryptSecret(stored string) (string, error) {
	if !SecretEncrypted(stored) {
		return stored, nil
	}
	a, err := secretsAEAD()
	if err != nil {
		return "", err
	}
	data, err := base64.RawStdEncoding.DecodeString(strings.TrimPrefix(stored, secretPrefix))
	if err != nil || len(data) < a.NonceSize() {
		return "", errors.New("segredo cifrado corrompido")
	}
	plain, err := a.Open(nil, data[:a.NonceSize()], data[a.NonceSize():], nil)
	return string(plain), err
}
