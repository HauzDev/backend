package db_tables

import "time"

// OAuthApp é um aplicativo de terceiros que usa o Hauz como provedor OAuth2. O client_id é o ID.
// Apps nunca são apagados do banco: a linha continua para o username não ser reutilizado.
type OAuthApp struct {
	TableID
	// nil quando a conta dona foi excluída: o app para de funcionar.
	OwnerID      *uint64     `gorm:"index:idx_oauth_app_owner" json:"-"`
	Owner        *User       `gorm:"foreignKey:OwnerID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"-"`
	Username     string      `gorm:"not null;type:varchar;<-:create" json:"username"` // fixo para sempre
	LcUsername   string      `gorm:"not null;type:varchar;uniqueIndex:idx_oauth_app_username;<-:create" json:"-"`
	Name         string      `gorm:"not null;type:varchar" json:"name"`
	Description  string      `gorm:"type:text" json:"description"`
	Website      string      `gorm:"type:varchar" json:"website"`
	RedirectURIs StringArray `gorm:"not null" json:"redirect_uris"`
	Confidential bool        `gorm:"not null;<-:create" json:"confidential"`
	SecretHash   string      `gorm:"type:varchar" json:"-"` // vazio em apps públicos
	DeletedAt    *time.Time  `json:"-"`
	CreatedAt    time.Time   `gorm:"not null" json:"created_at"`
	UpdatedAt    time.Time   `gorm:"not null" json:"updated_at"`
}

// OAuthGrant é a autorização que uma conta deu a um app.
type OAuthGrant struct {
	UserID    uint64    `gorm:"primaryKey;autoIncrement:false" json:"-"`
	User      User      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	AppID     uint64    `gorm:"primaryKey;autoIncrement:false;index:idx_oauth_grant_app" json:"-"`
	App       OAuthApp  `gorm:"foreignKey:AppID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"app"`
	Scope     string    `gorm:"not null;type:varchar" json:"scope"`
	CreatedAt time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null" json:"updated_at"`
}

// OAuthCode é um authorization code (uso único). Só o hash é guardado.
type OAuthCode struct {
	Hash     string   `gorm:"primaryKey;type:varchar"`
	FamilyID uint64   `gorm:"not null"` // tokens emitidos a partir deste código
	UserID   uint64   `gorm:"not null;index:idx_oauth_code_grant,priority:1"`
	User     User     `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	AppID    uint64   `gorm:"not null;index:idx_oauth_code_grant,priority:2"`
	App      OAuthApp `gorm:"foreignKey:AppID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	// redirect_uri enviado em /authorize ("" se foi omitido); precisa se repetir em /token.
	RedirectURI   string    `gorm:"type:varchar"`
	Scope         string    `gorm:"not null;type:varchar"`
	CodeChallenge string    `gorm:"not null;type:varchar"`
	ExpiresAt     time.Time `gorm:"not null"`
	UsedAt        *time.Time
}

// OAuthToken é um access ou refresh token. Só o hash é guardado.
type OAuthToken struct {
	Hash      string    `gorm:"primaryKey;type:varchar"`
	Kind      string    `gorm:"not null;type:varchar"` // access, refresh
	FamilyID  uint64    `gorm:"not null;index:idx_oauth_token_family"`
	UserID    uint64    `gorm:"not null;index:idx_oauth_token_grant,priority:1"`
	User      User      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	AppID     uint64    `gorm:"not null;index:idx_oauth_token_grant,priority:2"`
	App       OAuthApp  `gorm:"foreignKey:AppID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Scope     string    `gorm:"not null;type:varchar"`
	ExpiresAt time.Time `gorm:"not null"`
	RevokedAt *time.Time
	CreatedAt time.Time `gorm:"not null"`
}
