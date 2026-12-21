package db_helpers

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
)

func EmailUsed(email string, data *gorm.DB) bool {
	db := getReadDB(data)
	var exists int
	err := db.Model(&_db.User{}).Select("1").Where("email = ?", strings.ToLower(email)).Limit(1).Find(&exists).Error
	if err != nil {
		return true
	}
	return exists == 1
}

func CreateAcc(email string, password string, inviteCode string, database *gorm.DB) (*uint64, error) {
	db := getWriteDB(database)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var userID uint64
	err := db.Transaction(func(tx *gorm.DB) error {
		var invite _db.Invite
		// Só aceita convites não usados, não revogados e dentro do prazo.
		if err := tx.Where("code = ?", inviteCode).Where(inviteUsable).First(&invite).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInviteUnavailable
			}
			return err
		}

		now := time.Now()
		user := _db.User{Email: email, Password: password, TermsVersion: _db.CurrentTermsVersion, TermsAcceptedAt: &now}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		// Consome o convite. A condição "used_by_id IS NULL" garante que a
		// marcação seja atômica mesmo sob requisições concorrentes.
		res := tx.Model(&_db.Invite{}).
			Where("id = ?", invite.ID).Where(inviteUsable).
			Update("used_by_id", user.ID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrInviteUnavailable
		}

		userID = user.ID
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &userID, nil
}

func AccByEmail(email string, data *gorm.DB) (*_db.User, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var usr *_db.User
	err := db.Where("email = ?", strings.ToLower(email)).First(&usr).Error
	if err != nil {
		return nil, err
	}
	return usr, nil
}
