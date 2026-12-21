package db_tables

import db_enums "hauz.dev/api/db/enums"

type CommunityRole struct {
	TableID
	CommunityID uint64                 `gorm:"not null;index:idx_comm_role_comm" json:"-"`
	Community   Community              `gorm:"foreignKey:CommunityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Name        string                 `gorm:"not null;type:varchar" json:"name"`
	Position    uint8                  `gorm:"not null;index:idx_comm_role_pos" json:"position"`
	Permissions db_enums.CommunityPerm `gorm:"not null;default:0" json:"permissions"`
	Color       *uint32                `json:"color"`
	// Hoist: quem tem o cargo aparece num grupo próprio na lista de membros.
	Hoist bool `gorm:"not null;default:false" json:"hoist"`
	// Cargo protegido de um app instalado (não se apaga nem se dá/tira dos membros; some com o app).
	AppID *uint64 `gorm:"index:idx_comm_role_app" json:"app_id,omitempty"`
}
type CommunityMemberRole struct {
	CommunityID     uint64        `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Community       Community     `gorm:"foreignKey:CommunityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	ProfileID       uint64        `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Profile         Profile       `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	CommunityRoleID uint64        `gorm:"primaryKey;autoIncrement:false" json:"id"`
	CommunityRole   CommunityRole `gorm:"foreignKey:CommunityRoleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}
