package extra

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/nbutton23/zxcvbn-go"
	passwordvalidator "github.com/wagslane/go-password-validator"
	"golang.org/x/crypto/argon2"
)

type Params struct {
	Memory      uint32 // Memória em KiB (ex: 64MB = 64 * 1024)
	Iterations  uint32 // Número de iterações (tempo)
	Parallelism uint8  // Número de threads (paralelismo)
	SaltLength  uint32 // Tamanho do salt em bytes
	KeyLength   uint32 // Tamanho da chave gerada (hash) em bytes
}

var params = &Params{
	Memory:      82 * 1024,
	Iterations:  5,
	Parallelism: 3,
	SaltLength:  20,
	KeyLength:   40,
}

var minEntropy float64 = 60

const (
	maxArgonMemoryKiB   = 128 * 1024
	maxArgonIterations  = 10
	maxArgonParallelism = 8
)

func PasswordHash(senha string) (string, error) {
	salt := make([]byte, params.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey([]byte(senha), salt, params.Iterations, params.Memory, params.Parallelism, params.KeyLength)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encodedHash := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, params.Memory, params.Iterations, params.Parallelism, b64Salt, b64Hash)

	return encodedHash, nil
}

func PasswordVerify(senha string, hashCodificado string) (bool, error) {
	partes := strings.Split(hashCodificado, "$")
	if len(partes) != 6 {
		return false, errors.New("formato de hash inválido")
	}

	var version int
	_, err := fmt.Sscanf(partes[2], "v=%d", &version)
	if err != nil {
		return false, err
	}
	if version != argon2.Version {
		return false, errors.New("versão do argon2 incompatível")
	}

	p := &Params{}
	if n, scanErr := fmt.Sscanf(partes[3], "m=%d,t=%d,p=%d", &p.Memory, &p.Iterations, &p.Parallelism); scanErr != nil || n != 3 {
		return false, errors.New("parâmetros de Argon2 inválidos")
	}
	if p.Memory < 8*uint32(p.Parallelism) || p.Memory > maxArgonMemoryKiB ||
		p.Iterations == 0 || p.Iterations > maxArgonIterations ||
		p.Parallelism == 0 || p.Parallelism > maxArgonParallelism {
		return false, errors.New("parâmetros de Argon2 fora dos limites permitidos")
	}

	salt, err := base64.RawStdEncoding.DecodeString(partes[4])
	if err != nil {
		return false, err
	}

	decodedHash, err := base64.RawStdEncoding.DecodeString(partes[5])
	if err != nil {
		return false, err
	}
	if len(salt) < 8 || len(salt) > 64 || len(decodedHash) < 16 || len(decodedHash) > 64 {
		return false, errors.New("salt ou hash de Argon2 com tamanho inválido")
	}
	p.KeyLength = uint32(len(decodedHash))

	outroHash := argon2.IDKey([]byte(senha), salt, p.Iterations, p.Memory, p.Parallelism, p.KeyLength)

	return subtle.ConstantTimeCompare(decodedHash, outroHash) == 1, nil
}

func PasswordGetEntropy(password string, email string) bool {
	err := passwordvalidator.Validate(password, minEntropy)
	if err != nil {
		return false
	}

	zxre := zxcvbn.PasswordStrength(password, []string{email})
	if zxre.Score < 3 {
		return false
	}

	return true
}

func Sha256(data string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(data)))
}
