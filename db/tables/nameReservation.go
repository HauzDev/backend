package db_tables

import "time"

// NameReservation guarda um nome para quem o usou (ou pediu) por último. Só o titular pode usá-lo até ExpiresAt.
type NameReservation struct {
	Namespace string    `gorm:"primaryKey;type:varchar"`
	LcName    string    `gorm:"primaryKey;type:varchar"`
	ProfileID *uint64   // Perfil (pessoal ou de organização) titular
	UserID    *uint64   // Conta titular
	ExpiresAt time.Time `gorm:"not null"`
}
