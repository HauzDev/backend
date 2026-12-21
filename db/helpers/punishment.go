package db_helpers

import (
	"errors"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
)

// IsAccountBanned: existe suspensão ou banimento em vigor.
func IsAccountBanned(userID uint64, data *gorm.DB) (bool, error) {
	db := getReadDB(data)
	if db == nil {
		return false, errors.New("DB não disponível")
	}
	var n int64
	err := db.Model(&_db.UserPunishment{}).
		Where("user_id = ? AND type IN ? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now())",
			userID, []db_enums.PunishmentType{db_enums.PunishmentSuspend, db_enums.PunishmentBan}).
		Count(&n).Error
	return n > 0, err
}

// LoginBlock devolve o código de erro que impede o usuário de abrir uma sessão, ou 0.
func LoginBlock(userID uint64, data *gorm.DB) (int, error) {
	banned, err := IsAccountBanned(userID, data)
	if err != nil {
		return 0, err
	}
	if banned {
		return api_errors.AccountBanned, nil
	}
	if extra.EmailVerificationRequired() {
		var unverified int64
		if err := getReadDB(data).Model(&_db.User{}).Where("id = ? AND email_verified = false", userID).Count(&unverified).Error; err != nil {
			return 0, err
		}
		if unverified > 0 {
			return api_errors.EmailNotVerified, nil
		}
	}
	if _, err := GetUserInvite(userID, data); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return api_errors.InviteRequired, nil
		}
		return 0, err
	}
	return 0, nil
}
