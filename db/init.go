package db

import "gorm.io/gorm"

func runAllRaw(db *gorm.DB) error {
	// get_feed nunca foi usada (o feed é montado em Go); remove-a de bancos já criados.
	list := []string{"DROP FUNCTION IF EXISTS get_feed"}
	list = append(list, rawNotificationTriggers...)
	list = append(list, rawCommunityTriggers...)
	list = append(list, rawPostTriggers...)

	for _, sql := range list {
		if err := db.Exec(sql).Error; err != nil {
			return err
		}
	}

	return nil
}
