package db_tables

import (
	"time"

	"gorm.io/gorm"
)

// EventAttendee é a inscrição de um perfil em um evento (fragmento EVENT de uma postagem).
type EventAttendee struct {
	FragmentID uint64        `gorm:"primaryKey;autoIncrement:false" json:"event_id"`
	Fragment   *PostFragment `gorm:"foreignKey:FragmentID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	ProfileID  uint64        `gorm:"primaryKey;autoIncrement:false;index:idx_event_attendee_profile" json:"-"`
	Profile    *Profile      `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"profile,omitempty"`
	CreatedAt  time.Time     `gorm:"not null" json:"created_at"`

	// Controle dos lembretes enviados pelo job de eventos
	ReminderSent bool `gorm:"default:false;not null;index:idx_event_attendee_reminder" json:"-"`
	StartSent    bool `gorm:"default:false;not null;index:idx_event_attendee_start" json:"-"`
}

func (f *PostFragment) AfterFind(tx *gorm.DB) error {
	if f.Type != "EVENT" {
		return nil
	}
	var count int64
	if err := tx.Session(&gorm.Session{NewDB: true}).Model(&EventAttendee{}).Where("fragment_id = ?", f.ID).Count(&count).Error; err != nil {
		return err
	}
	f.Attendees = &count
	return nil
}
