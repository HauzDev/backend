package db_helpers

import (
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// SetCommunityVerification dá ou tira (VerificationNone) o selo da comunidade.
func SetCommunityVerification(communityID uint64, v db_enums.VerificationType, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.Community{}).Where("id = ?", communityID).Update("verification", v).Error
}
