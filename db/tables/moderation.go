package db_tables

import (
	"time"

	. "hauz.dev/api/db/enums"
)

// Report é uma denúncia. Os IDs não têm chave estrangeira de propósito: a denúncia sobrevive ao alvo.
type Report struct {
	TableID
	ReporterID  uint64           `gorm:"not null;index:idx_report_reporter" json:"reporter_id"`
	TargetType  ReportTargetType `gorm:"type:varchar;not null" json:"target_type"`
	PostID      *uint64          `gorm:"index:idx_report_post" json:"post_id,omitempty"`
	ProfileID   uint64           `gorm:"not null;index:idx_report_profile" json:"-"` // Perfil denunciado (ou autor da postagem)
	CommunityID *uint64          `gorm:"index:idx_report_community" json:"-"`
	Reason      ReportReason     `gorm:"type:varchar;not null" json:"reason"`
	Details     string           `gorm:"type:text" json:"details,omitempty"`
	Status      ReportStatus     `gorm:"type:varchar;not null;default:'OPEN';index:idx_report_status" json:"status"`
	HandledByID *uint64          `json:"handled_by_id,omitempty"`
	Note        string           `gorm:"type:text" json:"note,omitempty"`
	CreatedAt   time.Time        `gorm:"not null;index:idx_report_created" json:"created_at"`
	HandledAt   *time.Time       `json:"handled_at,omitempty"`

	// Fila da moderação da comunidade, independente da fila da plataforma (status).
	CommunityStatus ReportStatus `gorm:"type:varchar;not null;default:'OPEN'" json:"community_status,omitempty"`
	CommunityNote   string       `gorm:"type:text" json:"community_note,omitempty"`

	Profile *Profile `gorm:"-" json:"profile,omitempty"`
	Post    *Post    `gorm:"-" json:"post,omitempty"`
	// Quem denunciou e quem decidiu: só a moderação da plataforma recebe.
	Reporter  *Profile `gorm:"-" json:"reporter,omitempty"`
	HandledBy *Profile `gorm:"-" json:"handled_by,omitempty"`
}

type PlatformAuditLog struct {
	TableID
	AuthorID uint64 `gorm:"not null;index:idx_platform_audit_author" json:"author_id"`
	Action   string `gorm:"type:varchar;not null" json:"action"`
	AuditDetails
	CreatedAt time.Time `gorm:"not null;index:idx_platform_audit_created" json:"created_at"`
}

type ProfileBlock struct {
	BlockerID uint64    `gorm:"primaryKey;autoIncrement:false" json:"-"`
	BlockedID uint64    `gorm:"primaryKey;autoIncrement:false;index:idx_block_blocked" json:"-"`
	Blocker   Profile   `gorm:"foreignKey:BlockerID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Blocked   *Profile  `gorm:"foreignKey:BlockedID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"profile,omitempty"`
	CreatedAt time.Time `gorm:"not null" json:"created_at"`
}

// OrganizationMemberCommunity: comunidades que um membro restrito pode acessar agindo pela organização.
type OrganizationMemberCommunity struct {
	OrganizationID uint64             `gorm:"primaryKey;autoIncrement:false" json:"-"`
	UserID         uint64             `gorm:"primaryKey;autoIncrement:false" json:"-"`
	CommunityID    uint64             `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Member         OrganizationMember `gorm:"belongsTo;foreignKey:OrganizationID,UserID;references:OrganizationID,UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Community      Community          `gorm:"foreignKey:CommunityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}
