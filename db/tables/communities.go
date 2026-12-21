package db_tables

import (
	"strings"
	"time"

	"gorm.io/gorm"

	"hauz.dev/api/extra"

	. "hauz.dev/api/db/enums"
)

type Community struct {
	HiddenTableID
	Suspension
	Name         string                  `gorm:"uniqueIndex:idx_community_name;not null;type:varchar" json:"name"`
	LcName       string                  `gorm:"uniqueIndex:idx_community_lcname;not null;type:varchar" json:"-"`
	Description  string                  `gorm:"type:text" json:"description"`
	Avatar       string                  `gorm:"type:varchar;default:'';not null" json:"avatar,omitempty"`
	Banner       string                  `gorm:"type:varchar;default:'';not null" json:"banner,omitempty"`
	Members      []CommunityMember       `gorm:"foreignKey:CommunityID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Roles        []CommunityRole         `gorm:"foreignKey:CommunityID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	AuditLogs    []CommunityAuditLog     `gorm:"foreignKey:CommunityID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Channels     []CommunityChannel      `gorm:"foreignKey:CommunityID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Posts        []Post                  `gorm:"foreignKey:CommunityID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	CreatedAt    time.Time               `gorm:"not null" json:"-"`
	OwnerID      uint64                  `gorm:"not null;index:idx_community_owner" json:"-"`
	Owner        Profile                 `gorm:"foreignKey:OwnerID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
	Visibility   CommunityVisibilityType `gorm:"not null;type:varchar;index:idx_community_visibility" json:"visibility"`
	Verification VerificationType        `gorm:"type:varchar;default:'';not null" json:"verification,omitempty"` // selo dado por um Admin

	ActiveMembers *int64 `gorm:"-" json:"active_members,omitempty"` // última semana, só na busca
	Unread        bool   `gorm:"-" json:"unread,omitempty"`         // só na lista "minhas comunidades": algum canal tem novidade
}

func (c *Community) BeforeCreate(tx *gorm.DB) (err error) {
	if c.LcName == "" {
		c.LcName = strings.ToLower(c.Name)
	}
	if c.ID == 0 {
		c.ID = extra.NextSnowflake()
	}
	if c.Visibility == "" {
		c.Visibility = CommunityVisibilityTypePublic
	}
	return nil
}

type CommunityMember struct {
	CommunityID    uint64                    `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Community      Community                 `gorm:"foreignKey:CommunityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	ProfileID      uint64                    `gorm:"primaryKey;autoIncrement:false;index:idx_comm_member_profile" json:"-"`
	Profile        *Profile                  `gorm:"foreignKey:ProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"profile,omitempty"`
	Status         CommunityMemberStatusType `gorm:"not null;type:varchar;index:idx_comm_member_status" json:"-"`
	Roles          []CommunityMemberRole     `gorm:"foreignKey:CommunityID,ProfileID;references:CommunityID,ProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	RoleIDS        *[]string                 `gorm:"-" json:"roles,omitempty"`
	Presence       string                    `gorm:"-" json:"presence,omitempty"` // só na barra de membros
	CreatedAt      time.Time                 `gorm:"not null" json:"-"`
	JoinedAt       time.Time                 `gorm:"not null" json:"joined_at"`
	MutedUntil     *time.Time                `gorm:"index:idx_comm_member_muted_until" json:"muted_until,omitempty"`
	MutedRemaining *int64                    `gorm:"-" json:"muted_remaining_seconds,omitempty"` // só para quem pode moderar membros
	BannedUntil    *time.Time                `json:"banned_until,omitempty"`                     // nil com status BANNED: permanente
	BanReason      string                    `gorm:"type:varchar" json:"-"`
	Position       *uint64                   `json:"-"` // ordem na lista de comunidades do perfil; nil: no fim
}

func (c *CommunityMember) BeforeCreate(tx *gorm.DB) (err error) {
	if c.JoinedAt.IsZero() {
		c.JoinedAt = time.Now()
	}
	return nil
}

type CommunityAuditLog struct {
	TableID
	CommunityID uint64    `gorm:"not null;index:idx_comm_audit_comm" json:"-"`
	Community   Community `gorm:"foreignKey:CommunityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"community"`
	ActionFlag  uint64    `gorm:"not null;index:idx_comm_audit_action" json:"action_flag"`
	Action      string    `gorm:"-" json:"action"` // nome de ActionFlag, preenchido na leitura
	AuditDetails
	AuthorID      uint64    `gorm:"not null;index:idx_comm_audit_author" json:"-"`
	Author        User      `gorm:"foreignKey:AuthorID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;" json:"-"`
	AuthorProfile *Profile  `gorm:"-" json:"author"`
	CreatedAt     time.Time `gorm:"not null;index:idx_comm_audit_created" json:"created_at"`
}

// AfterFind dá nome à ação.
func (l *CommunityAuditLog) AfterFind(*gorm.DB) error {
	l.Action = CommunityAuditActions[l.ActionFlag]
	return nil
}
