package db_helpers

import (
	"encoding/binary"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
)

var (
	webAuthnOnce sync.Once
	webAuthn     *webauthn.WebAuthn
	webAuthnErr  error
)

// WebAuthn devolve a configuração do Relying Party.
// Variáveis: WEBAUTHN_RP_ID (padrão: DOMAIN) e WEBAUTHN_ORIGINS (lista separada por vírgula, padrão: https://DOMAIN).
func WebAuthn() (*webauthn.WebAuthn, error) {
	webAuthnOnce.Do(func() {
		rpID := os.Getenv("WEBAUTHN_RP_ID")
		if rpID == "" {
			rpID = os.Getenv("DOMAIN")
		}
		var origins []string
		for _, o := range strings.Split(os.Getenv("WEBAUTHN_ORIGINS"), ",") {
			if o = strings.TrimSpace(o); o != "" {
				origins = append(origins, o)
			}
		}
		if len(origins) == 0 && rpID != "" {
			origins = []string{"https://" + rpID}
		}
		webAuthn, webAuthnErr = webauthn.New(&webauthn.Config{
			RPID:          rpID,
			RPDisplayName: "Hauz",
			RPOrigins:     origins,
		})
	})
	return webAuthn, webAuthnErr
}

// WebAuthnUser adapta um usuário e suas passkeys para a biblioteca WebAuthn.
type WebAuthnUser struct {
	User     *_db.User
	Passkeys []_db.Passkey
	creds    []webauthn.Credential
}

func WebAuthnHandle(userID uint64) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, userID)
	return b
}

func (u *WebAuthnUser) WebAuthnID() []byte          { return WebAuthnHandle(u.User.ID) }
func (u *WebAuthnUser) WebAuthnName() string        { return u.User.Email }
func (u *WebAuthnUser) WebAuthnDisplayName() string { return u.User.Email }
func (u *WebAuthnUser) WebAuthnCredentials() []webauthn.Credential {
	return u.creds
}

func LoadWebAuthnUser(user *_db.User, data *gorm.DB) (*WebAuthnUser, error) {
	db := getReadDB(data)
	if db == nil || user == nil {
		return nil, errors.New("DB não disponível")
	}
	var passkeys []_db.Passkey
	if err := db.Where("user_id = ?", user.ID).Order("created_at ASC").Find(&passkeys).Error; err != nil {
		return nil, err
	}
	u := &WebAuthnUser{User: user, Passkeys: passkeys}
	for _, p := range passkeys {
		u.creds = append(u.creds, p.Credential())
	}
	return u, nil
}

func (u *WebAuthnUser) PasskeyByCredentialID(id []byte) *_db.Passkey {
	for i := range u.Passkeys {
		if string(u.Passkeys[i].CredentialID) == string(id) {
			return &u.Passkeys[i]
		}
	}
	return nil
}

func CountUserPasskeys(userID uint64, data *gorm.DB) (int64, error) {
	db := getReadDB(data)
	var n int64
	err := db.Model(&_db.Passkey{}).Where("user_id = ?", userID).Count(&n).Error
	return n, err
}

// SavePasskeyUse atualiza o contador de assinatura e o último uso após um login/verificação.
func SavePasskeyUse(passkey *_db.Passkey, cred *webauthn.Credential, data *gorm.DB) error {
	db := getWriteDB(data)
	var p _db.Passkey
	p.SetCredential(cred)
	now := time.Now()
	p.LastUsedAt = &now
	return db.Model(&_db.Passkey{}).Where("id = ?", passkey.ID).Select(passkeyUseColumns).Updates(&p).Error
}

// Colunas reescritas a cada uso (o ID da credencial e a chave não mudam).
var passkeyUseColumns = []string{
	"AttestationType", "AttestationFormat", "Transports", "UserPresent", "UserVerified", "BackupEligible", "BackupState",
	"AAGUID", "SignCount", "CloneWarning", "Attachment", "AttestationClientDataHash", "AttestationAuthData",
	"AttestationAlgorithm", "AttestationObject", "ExtResidentKey", "ExtCredProtect", "ExtMinPinLength",
	"ExtPRFEnabled", "ExtLargeBlobSupported", "ExtHMACSecret", "ExtCredBlobSet", "LastUsedAt",
}

func CreatePasskey(user *_db.User, name string, cred *webauthn.Credential, data *gorm.DB) (*_db.Passkey, error) {
	db := getWriteDB(data)
	p := &_db.Passkey{
		UserID:    user.ID,
		Name:      name,
		CreatedAt: time.Now(),
	}
	p.SetCredential(cred)
	if err := db.Create(p).Error; err != nil {
		return nil, err
	}
	return p, nil
}

// UserSecondFactors lista os métodos de verificação em duas etapas disponíveis ("otp", "passkey").
func UserSecondFactors(user *_db.User, data *gorm.DB) ([]string, error) {
	var out []string
	if user.OTPEnabled && user.OTPSecret != nil {
		out = append(out, "otp")
	}
	n, err := CountUserPasskeys(user.ID, data)
	if err != nil {
		return nil, err
	}
	if n > 0 {
		out = append(out, "passkey")
	}
	return out, nil
}
