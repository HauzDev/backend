package db_helpers

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// ListProfileBetaFlags devolve as flags do perfil (lista vazia, nunca nula).
func ListProfileBetaFlags(profileID uint64, tx *gorm.DB) ([]db_enums.BetaFlag, error) {
	flags := []db_enums.BetaFlag{}
	err := getReadDB(tx).Model(&_db.ProfileBetaFlag{}).Where("profile_id = ?", profileID).Order("flag").Pluck("flag", &flags).Error
	return flags, err
}

// AddProfileBetaFlag dá a flag ao perfil; já ter não é erro.
func AddProfileBetaFlag(profileID uint64, flag db_enums.BetaFlag, tx *gorm.DB) error {
	return getWriteDB(tx).Clauses(clause.OnConflict{DoNothing: true}).
		Create(&_db.ProfileBetaFlag{ProfileID: profileID, Flag: flag, CreatedAt: time.Now()}).Error
}

// RemoveProfileBetaFlag tira a flag do perfil; não ter não é erro.
func RemoveProfileBetaFlag(profileID uint64, flag db_enums.BetaFlag, tx *gorm.DB) error {
	return getWriteDB(tx).Where("profile_id = ? AND flag = ?", profileID, flag).Delete(&_db.ProfileBetaFlag{}).Error
}

// AddBetaFlagToAll dá a flag a todos os perfis de conta (não as organizações nem o perfil apagado).
// Devolve quantos perfis passaram a ter a flag agora.
func AddBetaFlagToAll(flag db_enums.BetaFlag, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Exec(
		`INSERT INTO profile_beta_flags (profile_id, flag, created_at)
		 SELECT profile_id, ?, ? FROM users WHERE profile_id IS NOT NULL AND id <> ?
		 ON CONFLICT DO NOTHING`, flag, time.Now(), db_enums.DeletedUserID)
	return res.RowsAffected, res.Error
}

// RemoveBetaFlagFromAll tira a flag de todos os perfis. Devolve quantos a perderam.
func RemoveBetaFlagFromAll(flag db_enums.BetaFlag, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Where("flag = ?", flag).Delete(&_db.ProfileBetaFlag{})
	return res.RowsAffected, res.Error
}

// CountBetaFlags devolve, por flag, quantos perfis a têm (flags sem ninguém ficam com 0).
func CountBetaFlags(tx *gorm.DB) (map[db_enums.BetaFlag]int64, error) {
	var rows []struct {
		Flag  db_enums.BetaFlag
		Count int64
	}
	if err := getReadDB(tx).Model(&_db.ProfileBetaFlag{}).Select("flag, COUNT(*) AS count").Group("flag").Scan(&rows).Error; err != nil {
		return nil, err
	}
	counts := map[db_enums.BetaFlag]int64{}
	for _, f := range db_enums.AllBetaFlags {
		counts[f] = 0
	}
	for _, r := range rows {
		counts[r.Flag] = r.Count
	}
	return counts, nil
}
