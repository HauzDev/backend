package db_tables

import "time"

// ProfilePresence é o status escolhido pelo perfil e a última vez que o socket dele respondeu.
type ProfilePresence struct {
	ProfileID uint64     `gorm:"primaryKey;autoIncrement:false"`
	Profile   Profile    `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Status    string     `gorm:"type:varchar;not null;default:'available'"`
	SeenAt    *time.Time `gorm:"index:idx_presence_seen"` // nil: sem WebSocket aberto
}

// ProfileAchievement é uma conquista já desbloqueada: não se perde depois.
type ProfileAchievement struct {
	ProfileID  uint64    `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Profile    Profile   `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Key        string    `gorm:"primaryKey;type:varchar" json:"key"`
	XP         int64     `gorm:"not null" json:"xp"`
	UnlockedAt time.Time `gorm:"not null" json:"unlocked_at"`
}

// Rule é uma regra da moderação; as subregras têm um só nível.
type Rule struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Subrules    []Rule `json:"subrules,omitempty"`
}

// CommunityRuleSet guarda as regras da comunidade (ChannelID 0) ou de um canal.
// Version sobe a cada mudança e obriga a aceitar de novo.
type CommunityRuleSet struct {
	CommunityID uint64    `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Community   Community `gorm:"foreignKey:CommunityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	ChannelID   uint64    `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Version     uint64    `gorm:"not null" json:"version"`
	Rules       []Rule    `gorm:"type:text;serializer:json" json:"rules"`
	UpdatedAt   time.Time `gorm:"not null" json:"updated_at"`
}

type CommunityRuleAcceptance struct {
	CommunityID uint64    `gorm:"primaryKey;autoIncrement:false"`
	Community   Community `gorm:"foreignKey:CommunityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	ChannelID   uint64    `gorm:"primaryKey;autoIncrement:false"`
	ProfileID   uint64    `gorm:"primaryKey;autoIncrement:false"`
	Profile     Profile   `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Version     uint64    `gorm:"not null"`
	AcceptedAt  time.Time `gorm:"not null"`
}

// ChannelSeen é a última visita do perfil ao canal.
type ChannelSeen struct {
	ProfileID uint64           `gorm:"primaryKey;autoIncrement:false"`
	Profile   Profile          `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	ChannelID uint64           `gorm:"primaryKey;autoIncrement:false"`
	Channel   CommunityChannel `gorm:"foreignKey:ChannelID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	SeenAt    time.Time        `gorm:"not null"`
}
