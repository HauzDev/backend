package db_helpers

import (
	"errors"
	"time"

	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
)

func GetUserByID(id uint64, data *gorm.DB) (*_db.User, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var user _db.User
	err := db.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// AcceptTerms grava a versão dos termos aceita pela conta.
func AcceptTerms(userID uint64, version string, at time.Time, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.User{}).Where("id = ?", userID).
		Updates(map[string]any{"terms_version": version, "terms_accepted_at": at}).Error
}
