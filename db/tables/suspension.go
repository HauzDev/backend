package db_tables

import "time"

// Suspension: suspensão aplicada pela plataforma a uma organização ou comunidade.
type Suspension struct {
	SuspendedAt      *time.Time `json:"suspended_at,omitempty"`
	SuspendedUntil   *time.Time `json:"suspended_until,omitempty"` // nil: até um Admin tirar
	SuspensionReason string     `gorm:"type:varchar;default:'';not null" json:"-"`
}

// IsSuspended: há suspensão em vigor.
func (s Suspension) IsSuspended() bool {
	return s.SuspendedAt != nil && (s.SuspendedUntil == nil || s.SuspendedUntil.After(time.Now()))
}
