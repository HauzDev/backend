package db_tables

import "time"

// UsernameChange é uma troca de username de um perfil (pessoal ou de organização). Serve para o limite semanal.
type UsernameChange struct {
	TableID
	ProfileID   uint64    `gorm:"not null;index:idx_username_change_profile,priority:1" json:"-"`
	UserID      uint64    `gorm:"not null" json:"-"` // Quem fez a troca
	OldUsername string    `gorm:"type:varchar;not null" json:"old_username"`
	NewUsername string    `gorm:"type:varchar;not null" json:"new_username"`
	CreatedAt   time.Time `gorm:"not null;index:idx_username_change_profile,priority:2" json:"created_at"`
}
