package db_tables

import (
	"time"

	. "hauz.dev/api/db/enums"
)

type Notification struct {
	TableID
	ProfileID uint64           `gorm:"not null;index:idx_notification_profile" json:"-"`
	Profile   *Profile         `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Type      NotificationType `gorm:"type:varchar;not null" json:"type"`
	ActorID   *uint64          `json:"-"`
	Actor     *Profile         `gorm:"foreignKey:ActorID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"actor,omitempty"`
	PostID    *uint64          `json:"post_id,omitempty"`
	NotificationDetails
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `gorm:"not null;index:idx_notification_created" json:"created_at"`
	// Preenchidos na listagem, que junta os avisos do mesmo assunto (ver ListProfileNotifications).
	Count  int        `gorm:"-" json:"count,omitempty"`  // quantas pessoas
	Actors []*Profile `gorm:"-" json:"actors,omitempty"` // as mais recentes, no máximo 3
	// Preenchidos na leitura (ver AttachNotificationContext).
	Excerpt      string `gorm:"-" json:"excerpt,omitempty"`      // começo da postagem ou do reconhecimento
	Organization string `gorm:"-" json:"organization,omitempty"` // username da organização
}
