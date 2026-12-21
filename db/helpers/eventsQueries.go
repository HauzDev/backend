package db_helpers

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// GetEventFragment devolve o fragmento de evento; ID == 0 se não existir.
func GetEventFragment(eventID uint64, tx *gorm.DB) (*_db.PostFragment, error) {
	var fragment _db.PostFragment
	err := getWriteDB(tx).Where("id = ? AND type = ?", eventID, db_enums.PostFragmentEvent).Limit(1).Find(&fragment).Error
	return &fragment, err
}

// GetPostFragmentByID devolve o fragmento pelo ID.
func GetPostFragmentByID(id uint64, tx *gorm.DB) (*_db.PostFragment, error) {
	var fragment _db.PostFragment
	err := getWriteDB(tx).Where("id = ?", id).First(&fragment).Error
	return &fragment, err
}

// AddEventAttendee inscreve o perfil no evento; retorna true se a inscrição é nova.
func AddEventAttendee(fragmentID, profileID uint64, tx *gorm.DB) (bool, error) {
	a := _db.EventAttendee{FragmentID: fragmentID, ProfileID: profileID, CreatedAt: time.Now()}
	res := getWriteDB(tx).Clauses(clause.OnConflict{DoNothing: true}).Create(&a)
	return res.RowsAffected > 0, res.Error
}

// RemoveEventAttendee cancela a inscrição do perfil no evento.
func RemoveEventAttendee(fragmentID, profileID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Where("fragment_id = ? AND profile_id = ?", fragmentID, profileID).Delete(&_db.EventAttendee{}).Error
}

// CountEventAttendees conta os inscritos no evento.
func CountEventAttendees(fragmentID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.EventAttendee{}).Where("fragment_id = ?", fragmentID).Count(&n).Error
	return n, err
}

// ListEventAttendeeIDs lista os perfis inscritos no evento.
func ListEventAttendeeIDs(fragmentID uint64, tx *gorm.DB) ([]uint64, error) {
	var ids []uint64
	err := getWriteDB(tx).Model(&_db.EventAttendee{}).Where("fragment_id = ?", fragmentID).Pluck("profile_id", &ids).Error
	return ids, err
}

// SetEventAttendeeNotices define os avisos de lembrete/início como enviados (ou não) para todos os inscritos.
func SetEventAttendeeNotices(fragmentID uint64, reminderSent, startSent bool, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.EventAttendee{}).Where("fragment_id = ?", fragmentID).
		Updates(map[string]interface{}{"reminder_sent": reminderSent, "start_sent": startSent}).Error
}

// UpdateEventFragment atualiza campos do fragmento e o updated_at do post.
func UpdateEventFragment(fragmentID, postID uint64, updates map[string]interface{}, now time.Time, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if err := db.Model(&_db.PostFragment{}).Where("id = ?", fragmentID).Updates(updates).Error; err != nil {
		return err
	}
	return db.Model(&_db.Post{}).Where("id = ?", postID).Update("updated_at", now).Error
}
