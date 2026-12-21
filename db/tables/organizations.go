package db_tables

import (
	"gorm.io/gorm"
	db_enums "hauz.dev/api/db/enums"
	"time"
)

type Organization struct {
	HiddenTableID
	Suspension
	ProfileID uint64                 `gorm:"uniqueIndex:idx_org_profile;not null" json:"-"`
	Profile   Profile                `gorm:"foreignKey:ProfileID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"profile"`
	Members   []OrganizationMember   `gorm:"foreignKey:OrganizationID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"members,omitempty"`
	Roles     []OrganizationRole     `gorm:"foreignKey:OrganizationID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"roles,omitempty"`
	AuditLogs []OrganizationAuditLog `gorm:"foreignKey:OrganizationID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"audit_logs,omitempty"`
	CreatedAt time.Time              `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time              `gorm:"not null" json:"updated_at"`
}

type OrganizationMember struct {
	OrganizationID uint64                   `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Organization   Organization             `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"organization"`
	UserID         uint64                   `gorm:"primaryKey;autoIncrement:false;index:idx_org_member_user" json:"-"`
	User           User                     `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Status         string                   `gorm:"not null;type:varchar;index:idx_org_member_status" json:"status"`
	Roles          []OrganizationMemberRole `gorm:"foreignKey:OrganizationID,MemberID;references:OrganizationID,UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"roles,omitempty"`
	CreatedAt      time.Time                `gorm:"not null" json:"created_at"`

	CommunitiesRestricted bool `gorm:"default:false;not null" json:"communities_restricted"`

	// Staff: quem está agindo é Admin da plataforma (preenchido na leitura, nunca gravado).
	Staff bool `gorm:"-" json:"-"`
}

type OrganizationAuditLog struct {
	TableID
	OrganizationID uint64       `gorm:"not null;index:idx_org_audit_org" json:"-"`
	Organization   Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"organization"`
	ActionFlag     uint64       `gorm:"not null;index:idx_org_audit_action" json:"action_flag"`
	Action         string       `gorm:"-" json:"action"` // nome de ActionFlag, preenchido na leitura
	AuditDetails
	AuthorID      uint64    `gorm:"not null;index:idx_org_audit_author" json:"-"`
	Author        User      `gorm:"foreignKey:AuthorID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
	AuthorProfile *Profile  `gorm:"-" json:"author"`
	CreatedAt     time.Time `gorm:"not null;index:idx_org_audit_created" json:"created_at"`
}

// AfterFind dá nome à ação.
func (l *OrganizationAuditLog) AfterFind(*gorm.DB) error {
	l.Action = db_enums.OrganizationAuditActions[l.ActionFlag]
	return nil
}
