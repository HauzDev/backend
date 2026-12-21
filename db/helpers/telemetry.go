package db_helpers

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	_db "hauz.dev/api/db/tables"
)

const (
	TelemetryOpen      = "open"
	TelemetryClose     = "close"
	TelemetryHeartbeat = "heartbeat"

	TelemetryPage      = "page"
	TelemetryPost      = "post"
	TelemetryProfile   = "profile"
	TelemetryCommunity = "community"
	TelemetryChannel   = "community_channel"

	// TelemetryFlag é a coluna de user_settings que desliga estes registros.
	TelemetryFlag = "telemetry_activity"

	// O cliente envia a cada 10 s; a folga cobre a variação do relógio e da rede.
	telemetryHeartbeatMin = 8 * time.Second
)

// TelemetryAllowed informa se a conta deixa registrar a navegação (padrão: sim).
func TelemetryAllowed(userID uint64, data *gorm.DB) (bool, error) {
	var off int64
	err := getWriteDB(data).Table("user_settings").Where("user_id = ? AND "+TelemetryFlag+" = false", userID).Count(&off).Error
	return off == 0, err
}

// RecordTelemetry grava o evento. Um heartbeat repetido do mesmo alvo antes da hora é ignorado,
// para o cliente não conseguir inflar o tempo de permanência.
func RecordTelemetry(e _db.TelemetryEvent, data *gorm.DB) error {
	db := getWriteDB(data)
	now := time.Now()
	if e.Event == TelemetryHeartbeat {
		var n int64
		err := db.Model(&_db.TelemetryEvent{}).
			Where("profile_id = ? AND target_type = ? AND target_id = ? AND page = ? AND event = ? AND created_at > ?",
				e.ProfileID, e.TargetType, e.TargetID, e.Page, e.Event, now.Add(-telemetryHeartbeatMin)).
			Count(&n).Error
		if err != nil || n > 0 {
			return err
		}
	}
	e.CreatedAt = now
	return db.Omit(clause.Associations).Create(&e).Error
}

// ClearTelemetry apaga toda a navegação registrada do perfil.
func ClearTelemetry(profileID uint64, data *gorm.DB) error {
	return getWriteDB(data).Where("profile_id = ?", profileID).Delete(&_db.TelemetryEvent{}).Error
}

// ForgetTelemetryPosts acompanha a limpeza do histórico (postID 0 = todas as postagens).
func ForgetTelemetryPosts(profileID, postID uint64, data *gorm.DB) error {
	q := getWriteDB(data).Where("profile_id = ? AND target_type = ?", profileID, TelemetryPost)
	if postID != 0 {
		q = q.Where("target_id = ?", postID)
	}
	return q.Delete(&_db.TelemetryEvent{}).Error
}
