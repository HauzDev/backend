package db_helpers

import (
	"time"

	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
)

// ReplaceRecoveryCodes troca a seed da conta e a lista de códigos de recuperação pelos códigos novos
// (em texto; só o hash com a seed é gravado).
func ReplaceRecoveryCodes(userID uint64, seed string, codes []string, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if err := db.Where("user_id = ?", userID).Delete(&_db.RecoveryCode{}).Error; err != nil {
		return err
	}
	if err := db.Model(&_db.User{}).Where("id = ?", userID).Update("recovery_seed", seed).Error; err != nil {
		return err
	}
	rows := make([]_db.RecoveryCode, 0, len(codes))
	for _, code := range codes {
		rows = append(rows, _db.RecoveryCode{UserID: userID, Hash: extra.RecoveryCodeHash(seed, code)})
	}
	return db.Create(&rows).Error
}

// UseRecoveryCode gasta um código de recuperação da conta. false se for inválido ou já usado.
func UseRecoveryCode(user *_db.User, code string, tx *gorm.DB) (bool, error) {
	code = extra.RecoveryCodeNormalize(code)
	if code == "" || user.RecoverySeed == nil {
		return false, nil
	}
	res := getWriteDB(tx).Model(&_db.RecoveryCode{}).
		Where("user_id = ? AND hash = ? AND used_at IS NULL", user.ID, extra.RecoveryCodeHash(*user.RecoverySeed, code)).
		Update("used_at", time.Now())
	return res.RowsAffected > 0, res.Error
}

// CountUnusedRecoveryCodes diz quantos códigos de recuperação ainda valem.
func CountUnusedRecoveryCodes(userID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.RecoveryCode{}).Where("user_id = ? AND used_at IS NULL", userID).Count(&n).Error
	return n, err
}
