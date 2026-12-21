package db_tables

import (
	"gorm.io/gorm"

	"hauz.dev/api/extra"
)

type TableID struct {
	ID uint64 `gorm:"primaryKey;autoIncrement:false" json:"id"`
}

func (base *TableID) BeforeCreate(tx *gorm.DB) error {
	if base.ID == 0 {
		base.ID = extra.NextSnowflake()
	}
	return nil
}

type HiddenTableID struct {
	ID uint64 `gorm:"primaryKey;autoIncrement:false" json:"-"`
}

func (base *HiddenTableID) BeforeCreate(tx *gorm.DB) error {
	if base.ID == 0 {
		base.ID = uint64(extra.NextSnowflake())
	}
	return nil
}
