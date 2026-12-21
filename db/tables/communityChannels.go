package db_tables

import (
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/extra"
)

type CommunityChannel struct {
	TableID
	Type        db_enums.CommunityChannelType `gorm:"not null;index:idx_comm_channel_type" json:"type"`
	Name        string                        `gorm:"not null;type:varchar" json:"name"`
	URL         string                        `gorm:"not null;default:'';type:varchar" json:"url,omitempty"` // só nos canais de link
	CommunityID uint64                        `gorm:"not null;index:idx_comm_channel_comm" json:"-"`
	Community   Community                     `gorm:"foreignKey:CommunityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	CreatedAt   time.Time                     `gorm:"not null" json:"-"`
	ParentID    *uint64                       `gorm:"index:idx_comm_channel_parent" json:"parent_id,omitempty"`
	Parent      *CommunityChannel             `gorm:"foreignKey:ParentID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"-"`
	RolePerms   []CommunityChannelRolePerm    `gorm:"foreignKey:CommunityChannelID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	MemberPerms []CommunityChannelMemberPerm  `gorm:"foreignKey:CommunityChannelID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Permissions db_enums.CommunityPerm        `gorm:"-" json:"permissions"`
	Unread      bool                          `gorm:"-" json:"unread,omitempty"` // há conteúdo depois da última visita
	Posts       []Post                        `gorm:"foreignKey:CommunityChannelID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"-"`
	Childs      []CommunityChannel            `gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Position    uint64                        `gorm:"not null;index:idx_comm_channel_position" json:"position"`
}

type CommunityChannelRolePerm struct {
	CommunityChannelID uint64                 `gorm:"primaryKey;autoIncrement:false" json:"-"`
	CommunityChannel   CommunityChannel       `gorm:"foreignKey:CommunityChannelID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	CommunityRoleID    uint64                 `gorm:"primaryKey;autoIncrement:false" json:"role_id"`
	CommunityRole      CommunityRole          `gorm:"foreignKey:CommunityRoleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"community_role,omitzero"`
	DeniedPerms        db_enums.CommunityPerm `gorm:"not null" json:"denied_perms"`
	AllowedPerms       db_enums.CommunityPerm `gorm:"not null" json:"allowed_perms"`
}

type CommunityChannelMemberPerm struct {
	CommunityChannelID uint64                 `gorm:"primaryKey;autoIncrement:false" json:"-"`
	CommunityChannel   CommunityChannel       `gorm:"foreignKey:CommunityChannelID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	CommunityID        uint64                 `gorm:"primaryKey;autoIncrement:false" json:"-"`
	ProfileID          uint64                 `gorm:"primaryKey;autoIncrement:false" json:"profile_id"`
	CommunityMember    CommunityMember        `gorm:"belongsTo;foreignKey:CommunityID,ProfileID;references:CommunityID,ProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"community_member,omitzero"`
	DeniedPerms        db_enums.CommunityPerm `gorm:"not null" json:"denied_perms"`
	AllowedPerms       db_enums.CommunityPerm `gorm:"not null" json:"allowed_perms"`
}

func (base *CommunityChannel) BeforeCreate(tx *gorm.DB) error {
	if base.ID == 0 {
		base.ID = extra.NextSnowflake()
	}
	if base.Position == 0 {
		base.Position = extra.NextSnowflake()
	}
	return nil
}
