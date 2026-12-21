package db_helpers

import (
	"gorm.io/gorm"

	. "hauz.dev/api/db"
)

func getReadDB(data *gorm.DB) *gorm.DB {
	if data != nil {
		return data
	}
	db := GetReadDB()
	if db == nil {
		return nil
	}
	return db
}

func getWriteDB(data *gorm.DB) *gorm.DB {
	if data != nil {
		return data
	}
	db := GetWriteDB()
	if db == nil {
		return nil
	}
	return db
}
