package db_tables

import "time"

type UserOAuth struct {
	TableID
	UserID     uint64    `gorm:"not null;index:idx_oauth_user_provider,priority:1" json:"user_id"`
	User       User      `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user"`
	Provider   string    `gorm:"not null;type:varchar;uniqueIndex:idx_provider_user,priority:1;index:idx_oauth_user_provider,priority:2" json:"provider"` // ex: github, google
	ProviderID string    `gorm:"not null;type:varchar;uniqueIndex:idx_provider_user,priority:2" json:"provider_id"`
	CreatedAt  time.Time `gorm:"not null" json:"created_at"`
}

type Session struct {
	TableID
	UserID    uint64    `gorm:"not null;index:idx_session_user" json:"user_id"`
	User      User      `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user"`
	PasskeyID *uint64   `gorm:"index:idx_session_passkey" json:"passkey_id,omitempty"`
	Passkey   *Passkey  `gorm:"foreignKey:PasskeyID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"passkey,omitempty"`
	LastUsed  time.Time `gorm:"not null;index:idx_session_last_used" json:"last_used"`
	CreatedAt time.Time `gorm:"not null" json:"created_at"`
	Token     string    `gorm:"not null;type:varchar;uniqueIndex:idx_session_token" json:"-"`
	ExpiresAt time.Time `gorm:"not null;index:idx_session_expires" json:"expires_at"`
	UserAgent string    `gorm:"not null;type:varchar" json:"user_agent"`
	SessionIP string    `gorm:"not null;type:varchar" json:"user_ip"`
}

type Passkey struct {
	TableID
	UserID       uint64 `gorm:"not null;index:idx_passkey_user" json:"-"`
	User         User   `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	CredentialID []byte `gorm:"uniqueIndex:idx_passkey_credential" json:"-"`
	PublicKey    []byte `gorm:"not null" json:"-"`

	// Resto da credencial WebAuthn (CredentialID e PublicKey ficam acima).
	AttestationType           string      `gorm:"type:varchar" json:"-"`
	AttestationFormat         string      `gorm:"type:varchar" json:"-"`
	Transports                StringArray `json:"-"`
	UserPresent               bool        `json:"-"`
	UserVerified              bool        `json:"-"`
	BackupEligible            bool        `json:"-"`
	BackupState               bool        `json:"-"`
	AAGUID                    []byte      `json:"-"`
	SignCount                 uint32      `json:"-"`
	CloneWarning              bool        `json:"-"`
	Attachment                string      `gorm:"type:varchar" json:"-"`
	AttestationClientDataHash []byte      `json:"-"`
	AttestationAuthData       []byte      `json:"-"`
	AttestationAlgorithm      int64       `json:"-"`
	AttestationObject         []byte      `json:"-"`
	ExtResidentKey            *bool       `json:"-"`
	ExtCredProtect            string      `gorm:"type:varchar" json:"-"`
	ExtMinPinLength           *uint       `json:"-"`
	ExtPRFEnabled             *bool       `json:"-"`
	ExtLargeBlobSupported     *bool       `json:"-"`
	ExtHMACSecret             *bool       `json:"-"`
	ExtCredBlobSet            *bool       `json:"-"`

	Name       string     `gorm:"type:varchar" json:"name"`
	CreatedAt  time.Time  `gorm:"not null" json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}
