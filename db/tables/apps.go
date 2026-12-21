package db_tables

import (
	"time"

	. "hauz.dev/api/db/enums"
)

// App é um bot de uma organização. Ele age por uma conta própria (User com IsApp) e um perfil, então tudo
// que vale para perfil em comunidades vale para ele. O token é "App [ID].[Segredo]" (só o sha256 do segredo
// é guardado) e não expira.
type App struct {
	TableID
	OrganizationID uint64       `gorm:"not null;index:idx_app_org" json:"-"`
	Organization   Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
	UserID         uint64       `gorm:"not null;uniqueIndex:idx_app_user" json:"-"`
	User           User         `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	ProfileID      uint64       `gorm:"not null;uniqueIndex:idx_app_profile" json:"-"`
	Profile        Profile      `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"profile"`
	CreatedByID    uint64       `gorm:"not null" json:"-"`
	TokenHash      string       `gorm:"type:varchar;not null;default:'';index:idx_app_token" json:"-"` // vazio: token invalidado
	Public         bool         `gorm:"not null;default:false" json:"public"`
	// Permissões de comunidade que o app pede ao ser instalado (o instalador pode desmarcar). Nunca inclui Admin.
	RequestedPermissions CommunityPerm `gorm:"not null;default:0" json:"permissions"`
	Verified             bool          `gorm:"not null;default:false" json:"verified"`
	CreatedAt            time.Time     `gorm:"not null" json:"created_at"`
	UpdatedAt            time.Time     `gorm:"not null" json:"updated_at"`

	// Preenchidos na leitura.
	Communities int64   `gorm:"-" json:"communities"`
	OrgUsername *string `gorm:"-" json:"organization,omitempty"` // só em app público
}

// AppWhitelist: quem pode instalar um app privado (além de quem gerencia a organização dele).
type AppWhitelist struct {
	AppID     uint64    `gorm:"primaryKey;autoIncrement:false" json:"-"`
	App       App       `gorm:"foreignKey:AppID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	UserID    uint64    `gorm:"primaryKey;autoIncrement:false" json:"-"`
	User      User      `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	CreatedAt time.Time `gorm:"not null" json:"created_at"`
}

// CommunityApp: um app instalado numa comunidade. RoleID é o cargo protegido criado quando o app pediu permissões.
type CommunityApp struct {
	CommunityID   uint64    `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Community     Community `gorm:"foreignKey:CommunityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	AppID         uint64    `gorm:"primaryKey;autoIncrement:false;index:idx_community_app_app" json:"-"`
	App           App       `gorm:"foreignKey:AppID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	InstalledByID uint64    `gorm:"not null" json:"-"`
	RoleID        *uint64   `json:"-"`
	CreatedAt     time.Time `gorm:"not null" json:"installed_at"`
}
