package db_helpers

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	_db "hauz.dev/api/db/tables"
)

// MaxTrustedDomains limita a lista de cada conta.
const MaxTrustedDomains = 500

var ErrTooManyTrustedDomains = errors.New("limite de domínios confiáveis")

// ListTrustedDomains devolve os domínios confiados pela conta, em ordem alfabética.
func ListTrustedDomains(userID uint64, tx *gorm.DB) ([]string, error) {
	domains := []string{}
	err := getWriteDB(tx).Model(&_db.TrustedDomain{}).Where("user_id = ?", userID).Order("domain").Pluck("domain", &domains).Error
	return domains, err
}

// AddTrustedDomain salva o domínio; repetir não é erro.
func AddTrustedDomain(userID uint64, domain string, tx *gorm.DB) error {
	db := getWriteDB(tx)
	var count int64
	if err := db.Model(&_db.TrustedDomain{}).Where("user_id = ? AND domain <> ?", userID, domain).Count(&count).Error; err != nil {
		return err
	}
	if count >= MaxTrustedDomains {
		return ErrTooManyTrustedDomains
	}
	return db.Omit("User").Clauses(clause.OnConflict{DoNothing: true}).Create(&_db.TrustedDomain{UserID: userID, Domain: domain}).Error
}

// RemoveTrustedDomain volta a perguntar antes de abrir o domínio.
func RemoveTrustedDomain(userID uint64, domain string, tx *gorm.DB) error {
	return getWriteDB(tx).Delete(&_db.TrustedDomain{}, "user_id = ? AND domain = ?", userID, domain).Error
}
