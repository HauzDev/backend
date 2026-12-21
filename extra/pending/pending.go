// Package pending guarda, no Redis, requisições que só são concluídas depois de uma verificação
// extra (captcha, OTP ou passkey). A rota original responde com um req_id (erros 2 e 3) e a rota de
// verificação executa a ação guardada.
//
// Cada pedido guarda o nome de uma ação (registrada com Register) e seus dados. O pedido inteiro é
// cifrado com AES-256-GCM antes de ir para o Redis, porque algumas ações carregam dados sensíveis
// (ex.: a senha de um login esperando captcha). A chave vem de PENDING_SECRET (64 caracteres hex);
// sem ela, uma chave aleatória é gerada ao iniciar e reiniciar a API invalida os req_id pendentes.
package pending

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"os"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"hauz.dev/api/extra"
)

type Method string

const (
	MethodCaptcha Method = "captcha"
	MethodOTP     Method = "otp"
	MethodPasskey Method = "passkey"

	// Uso interno: cadastro de uma nova passkey (POST /user/me/passkeys em duas etapas).
	MethodPasskeyRegister Method = "passkey_register"
)

const (
	DefaultTTL  = 10 * time.Minute
	MaxAttempts = 5
	keyPrefix   = "pending:"
)

// Verified descreve como a requisição foi verificada.
type Verified struct {
	Method    Method
	PasskeyID *uint64
	// Verdadeiro se a verificação foi feita com um código de recuperação do OTP (só em ações permitidas).
	Recovery bool
}

// Handler executa uma ação guardada e escreve a resposta.
type Handler func(c *gin.Context, payload json.RawMessage, v Verified)

type Request struct {
	ID      string   `json:"-"`
	UserID  uint64   `json:"user_id,omitempty"` // 0 quando não há usuário (ex.: captcha antes do login)
	Methods []Method `json:"methods"`

	// Se verdadeiro, a verificação precisa vir da mesma conta logada que criou o pedido.
	RequireSession bool `json:"require_session,omitempty"`

	// OTP: segredo alternativo a ser checado (confirmação de um novo segredo em /otp/renew).
	OTPSecret *string `json:"otp_secret,omitempty"`

	// Códigos de recuperação gerados junto com OTPSecret; só são gravados depois da confirmação.
	RecoveryCodes []string `json:"recovery_codes,omitempty"`
	RecoverySeed  string   `json:"recovery_seed,omitempty"`

	// Passkey: dados da sessão WebAuthn (JSON de webauthn.SessionData).
	WebAuthnSession []byte `json:"webauthn_session,omitempty"`

	// Ação a executar depois da verificação (vazio quando a rota de conclusão é outra, ex.: login com passkey).
	Action  string          `json:"action,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

func (r *Request) Allows(m Method) bool {
	for _, x := range r.Methods {
		if x == m {
			return true
		}
	}
	return false
}

var (
	handlersMu sync.RWMutex
	handlers   = map[string]Handler{}
)

// Register registra uma ação. Chame em init().
func Register(action string, h Handler) {
	handlersMu.Lock()
	defer handlersMu.Unlock()
	if _, exists := handlers[action]; exists {
		panic("ação pendente registrada duas vezes: " + action)
	}
	handlers[action] = h
}

var (
	recoveryMu      sync.RWMutex
	recoveryActions = map[string]bool{}
)

// AllowRecovery marca a ação como uma das poucas que aceitam código de recuperação no lugar do OTP.
// Chame em init().
func AllowRecovery(action string) {
	recoveryMu.Lock()
	defer recoveryMu.Unlock()
	recoveryActions[action] = true
}

// RecoveryAllowed diz se a ação aceita código de recuperação.
func RecoveryAllowed(action string) bool {
	recoveryMu.RLock()
	defer recoveryMu.RUnlock()
	return recoveryActions[action]
}

// Dispatch executa a ação diretamente. Retorna false se a ação não existir.
func Dispatch(c *gin.Context, action string, payload json.RawMessage, v Verified) bool {
	handlersMu.RLock()
	h, ok := handlers[action]
	handlersMu.RUnlock()
	if !ok {
		return false
	}
	h(c, payload, v)
	return true
}

// Run executa a ação de um pedido já retirado com Take.
func (r *Request) Run(c *gin.Context, v Verified) bool {
	return Dispatch(c, r.Action, r.Payload, v)
}

var (
	aeadOnce sync.Once
	aead     cipher.AEAD
)

func getAEAD() cipher.AEAD {
	aeadOnce.Do(func() {
		key, err := hex.DecodeString(os.Getenv("PENDING_SECRET"))
		if err != nil || len(key) != 32 {
			if os.Getenv("PENDING_SECRET") != "" {
				log.Println("PENDING_SECRET inválido (precisa de 64 caracteres hex); usando chave aleatória")
			}
			key = make([]byte, 32)
			if _, err := rand.Read(key); err != nil {
				panic(err)
			}
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			panic(err)
		}
		aead, err = cipher.NewGCM(block)
		if err != nil {
			panic(err)
		}
	})
	return aead
}

func seal(id string, r *Request) ([]byte, error) {
	plain, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	a := getAEAD()
	nonce := make([]byte, a.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return a.Seal(nonce, nonce, plain, []byte(id)), nil
}

func open(id string, data []byte) (*Request, error) {
	a := getAEAD()
	if len(data) < a.NonceSize() {
		return nil, errors.New("pedido corrompido")
	}
	plain, err := a.Open(nil, data[:a.NonceSize()], data[a.NonceSize():], []byte(id))
	if err != nil {
		return nil, err
	}
	var r Request
	if err := json.Unmarshal(plain, &r); err != nil {
		return nil, err
	}
	r.ID = id
	return &r, nil
}

func ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 3*time.Second)
}

// NewPayload serializa os dados de uma ação.
func NewPayload(v interface{}) (json.RawMessage, error) {
	return json.Marshal(v)
}

// Create guarda o pedido e devolve seu req_id.
func Create(r *Request) (string, error) {
	id, err := extra.GenString(40)
	if err != nil {
		return "", err
	}
	data, err := seal(id, r)
	if err != nil {
		return "", err
	}
	cx, cancel := ctx()
	defer cancel()
	if err := extra.Redis().Set(cx, keyPrefix+id, data, DefaultTTL).Err(); err != nil {
		return "", err
	}
	r.ID = id
	return id, nil
}

// Get devolve o pedido se ele existir, não tiver expirado e aceitar o método. (nil, nil) se não existir.
func Get(id string, m Method) (*Request, error) {
	if id == "" || len(id) > 64 {
		return nil, nil
	}
	cx, cancel := ctx()
	defer cancel()
	data, err := extra.Redis().Get(cx, keyPrefix+id).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r, err := open(id, data)
	if err != nil || !r.Allows(m) {
		return nil, nil
	}
	return r, nil
}

// Fail registra uma tentativa falha. Após MaxAttempts o pedido é descartado.
func Fail(id string) {
	cx, cancel := ctx()
	defer cancel()
	key := keyPrefix + id + ":attempts"
	n, err := extra.Redis().Incr(cx, key).Result()
	if err != nil {
		return
	}
	extra.Redis().Expire(cx, key, DefaultTTL)
	if n >= MaxAttempts {
		extra.Redis().Del(cx, keyPrefix+id, key)
	}
}

// Take remove o pedido (uso único, atômico) e o devolve. (nil, nil) se outro pedido já o consumiu.
func Take(id string) (*Request, error) {
	cx, cancel := ctx()
	defer cancel()
	data, err := extra.Redis().GetDel(cx, keyPrefix+id).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	extra.Redis().Del(cx, keyPrefix+id+":attempts")
	return open(id, data)
}
