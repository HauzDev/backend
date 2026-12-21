package db_helpers

import (
	"strings"

	"gorm.io/gorm"
)

// UsernameAvailable informa se holder pode usar o username: nenhum outro perfil o tem nem o reservou.
func UsernameAvailable(username string, holder NameHolder, tx *gorm.DB) (bool, error) {
	profile, err := GetProfileByUsername(strings.ToLower(username), tx)
	if err != nil {
		return false, err
	}
	if profile != nil && profile.ID != holder.ProfileID {
		return false, nil
	}
	reserved, err := UsernameReserved(username, holder, tx)
	return !reserved, err
}
