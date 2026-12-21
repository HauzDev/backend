package db_tables

import (
	"time"

	. "hauz.dev/api/db/enums"
)

type UserPunishmentLevel uint8

/*
Toda infração tem um status próprio, e a média determina

Infrações Básicas - Você pode tomar essa infração se violar uma regra da comunidade leve "sem querer", mesmo que as regras sejam
pensadas para serem difíceis de quebrar de forma acidental. Quando você não tem a intenção de quebrar, mas você a
quebra, reportam e um moderador pune.

Infrações Moderadas - Você pode tomar essa infração se violar uma regra da comunidade média, como spam, assédio, etc.
Infrações Graves
Infrações Muito Graves
Infrações Extremas
*/

var (
	UserPunishmentLevelBasic = UserPunishmentLevel(0)
)

type UserPunishment struct {
	TableID
	UserID uint64 `gorm:"not null;index:idx_user_punishment_user" json:"user_id"`
	User   User   `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`

	PunishedBy uint64 `gorm:"not null;index:idx_user_punishment_punished_by" json:"punished_by"`
	Punisher   User   `gorm:"foreignKey:PunishedBy;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`

	Level  UserPunishmentLevel `gorm:"not null;index:idx_user_punishment_level" json:"level"`
	Reason string              `gorm:"type:varchar" json:"reason,omitempty"`

	Type      PunishmentType `gorm:"type:varchar;not null;default:'WARN'" json:"type"`
	ExpiresAt *time.Time     `json:"expires_at,omitempty"` // nil: não expira
	RevokedAt *time.Time     `json:"revoked_at,omitempty"`
	RevokedBy *uint64        `json:"revoked_by,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}
