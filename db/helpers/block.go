package db_helpers

import (
	"errors"

	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
)

// IsBlockedBetween: um dos dois bloqueou o outro.
func IsBlockedBetween(a, b uint64, data *gorm.DB) (bool, error) {
	db := getReadDB(data)
	if db == nil {
		return false, errors.New("DB não disponível")
	}
	var n int64
	err := db.Model(&_db.ProfileBlock{}).
		Where("(blocker_id = ? AND blocked_id = ?) OR (blocker_id = ? AND blocked_id = ?)", a, b, b, a).
		Count(&n).Error
	return n > 0, err
}

func HasBlocked(blocker, blocked uint64, data *gorm.DB) (bool, error) {
	db := getReadDB(data)
	var n int64
	err := db.Model(&_db.ProfileBlock{}).Where("blocker_id = ? AND blocked_id = ?", blocker, blocked).Count(&n).Error
	return n > 0, err
}

// BlockedBetweenIDs devolve quem o perfil bloqueou e quem o bloqueou.
func BlockedBetweenIDs(profileID uint64, data *gorm.DB) ([]uint64, error) {
	var ids []uint64
	err := getReadDB(data).Raw(`SELECT blocked_id FROM profile_blocks WHERE blocker_id = ?
		UNION SELECT blocker_id FROM profile_blocks WHERE blocked_id = ?`, profileID, profileID).Scan(&ids).Error
	return ids, err
}
