package db_tables

import (
	"time"

	. "hauz.dev/api/db/enums"
)

// ProfileBetaFlag é uma flag de teste (db_enums.BetaFlag) dada a um perfil.
type ProfileBetaFlag struct {
	ProfileID uint64    `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Profile   Profile   `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Flag      BetaFlag  `gorm:"primaryKey;type:varchar;index:idx_beta_flag" json:"flag"`
	CreatedAt time.Time `gorm:"not null" json:"created_at"`
}
