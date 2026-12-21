package db_helpers

import (
	"log"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

const (
	// EventReminderBefore é a antecedência do EVENT_REMINDER.
	EventReminderBefore = 3 * time.Hour
	// eventStartedGrace: se o job atrasar mais que isso, o aviso de início é descartado.
	eventStartedGrace = time.Hour
)

type eventAttendeeRow struct {
	FragmentID uint64
	ProfileID  uint64
	PostID     uint64
	Title      string
	StartsAt   time.Time
}

// RunEventReminders envia os lembretes de eventos: EVENT_REMINDER até 3 horas antes do início e
// EVENT_STARTED quando o evento começa (se o job estiver mais de 1 hora atrasado, o aviso é descartado).
func RunEventReminders(data *gorm.DB) error {
	db := getWriteDB(data)
	now := time.Now()
	send := func(where string, args []interface{}, t db_enums.NotificationType, column string) error {
		var rows []eventAttendeeRow
		err := db.Table("event_attendees a").
			Select("a.fragment_id, a.profile_id, f.post_id, f.title, f.starts_at").
			Joins("JOIN post_fragments f ON f.id = a.fragment_id").
			Joins("JOIN posts p ON p.id = f.post_id").
			Where("p.deleted = false AND f.starts_at IS NOT NULL").
			Where(where, args...).
			Limit(500).Scan(&rows).Error
		if err != nil {
			return err
		}
		for _, r := range rows {
			postID := r.PostID
			if err := Notify(r.ProfileID, t, nil, &postID, _db.NotificationDetails{EventID: &r.FragmentID, Title: r.Title, StartsAt: &r.StartsAt}, db); err != nil {
				log.Println("evento: falha ao notificar:", err)
			}
			if err := db.Model(&_db.EventAttendee{}).Where("fragment_id = ? AND profile_id = ?", r.FragmentID, r.ProfileID).Update(column, true).Error; err != nil {
				return err
			}
		}
		return nil
	}
	if err := send("a.reminder_sent = false AND f.starts_at > ? AND f.starts_at <= ?", []interface{}{now, now.Add(EventReminderBefore)}, db_enums.NotificationEventReminder, "reminder_sent"); err != nil {
		return err
	}
	if err := send("a.start_sent = false AND f.starts_at <= ? AND f.starts_at > ?", []interface{}{now, now.Add(-eventStartedGrace)}, db_enums.NotificationEventStarted, "start_sent"); err != nil {
		return err
	}
	return nil
}

// StartEventReminderJob roda RunEventReminders a cada minuto.
func StartEventReminderJob() {
	go func() {
		for {
			if err := RunEventReminders(nil); err != nil {
				log.Println("evento: job de lembretes falhou:", err)
			}
			time.Sleep(time.Minute)
		}
	}()
}
