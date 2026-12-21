package db_helpers

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	_db "hauz.dev/api/db/tables"
)

const (
	PresenceAvailable = "available"
	PresenceDND       = "dnd"
	PresenceAFK       = "afk"
	PresenceOffline   = "offline"

	// presenceTTL cobre três pings do socket (30 s cada).
	presenceTTL = 90 * time.Second
)

// TouchPresence marca que o perfil está com o WebSocket aberto.
func TouchPresence(profileID uint64, data *gorm.DB) error {
	now := time.Now()
	return getWriteDB(data).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "profile_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"seen_at"}),
	}).Omit("Profile").Create(&_db.ProfilePresence{ProfileID: profileID, Status: PresenceAvailable, SeenAt: &now}).Error
}

// DropPresence marca o fim do último WebSocket do perfil.
func DropPresence(profileID uint64, data *gorm.DB) error {
	return getWriteDB(data).Model(&_db.ProfilePresence{}).Where("profile_id = ?", profileID).Update("seen_at", nil).Error
}

// SetPresenceStatus grava o status escolhido pelo perfil.
func SetPresenceStatus(profileID uint64, status string, data *gorm.DB) error {
	return getWriteDB(data).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "profile_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"status"}),
	}).Omit("Profile").Create(&_db.ProfilePresence{ProfileID: profileID, Status: status}).Error
}

// GetPresenceChoice é o status escolhido, mesmo sem socket aberto.
func GetPresenceChoice(profileID uint64, data *gorm.DB) (string, error) {
	var row _db.ProfilePresence
	err := getReadDB(data).Where("profile_id = ?", profileID).Limit(1).Find(&row).Error
	if row.Status == "" {
		row.Status = PresenceAvailable
	}
	return row.Status, err
}

// OnlinePresences devolve o status de quem está online entre os perfis; quem não está no mapa está offline.
func OnlinePresences(profileIDs []uint64, data *gorm.DB) (map[uint64]string, error) {
	out := map[uint64]string{}
	if len(profileIDs) == 0 {
		return out, nil
	}
	var rows []_db.ProfilePresence
	err := getReadDB(data).Where("profile_id IN ? AND seen_at > ? AND status <> ?", profileIDs, time.Now().Add(-presenceTTL), PresenceOffline).Find(&rows).Error
	for _, row := range rows {
		out[row.ProfileID] = row.Status
	}
	return out, err
}
