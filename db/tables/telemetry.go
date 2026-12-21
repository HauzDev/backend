package db_tables

import "time"

// TelemetryEvent é um registro de navegação: o perfil abriu, fechou ou continua vendo um alvo.
// Não guarda IP, aparelho, localização nem texto digitado.
type TelemetryEvent struct {
	HiddenTableID
	ProfileID uint64  `gorm:"not null;index:idx_telemetry_target,priority:1"`
	Profile   Profile `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Event     string  `gorm:"type:varchar;not null"` // open, close ou heartbeat

	// Alvo: TargetID para post, profile, community e community_channel; Page para page.
	TargetType string `gorm:"type:varchar;not null;index:idx_telemetry_target,priority:2"`
	TargetID   uint64 `gorm:"not null;default:0;index:idx_telemetry_target,priority:3"`
	Page       string `gorm:"type:varchar;not null;default:''"`

	CreatedAt time.Time `gorm:"not null;index:idx_telemetry_target,priority:4;index:idx_telemetry_created"`
}
