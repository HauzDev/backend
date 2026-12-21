package db_helpers

import (
	"errors"

	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
)

// GetUserSettings devolve as configurações da conta, criando-as com os valores padrão se ainda não existirem.
func GetUserSettings(userID uint64, data *gorm.DB) (*_db.UserSettings, error) {
	db := getWriteDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if err := db.Exec("INSERT INTO user_settings (user_id) VALUES (?) ON CONFLICT DO NOTHING", userID).Error; err != nil {
		return nil, err
	}
	var s _db.UserSettings
	if err := db.Where("user_id = ?", userID).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}
