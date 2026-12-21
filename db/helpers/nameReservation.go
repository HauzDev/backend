package db_helpers

import (
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	_db "hauz.dev/api/db/tables"
)

// Perfis de pessoas e de organizações dividem os mesmos usernames.
const (
	UsernameNamespace = "USERNAME"
	// NameReservationMonths é por quanto tempo um username fica reservado.
	NameReservationMonths = 6
)

// NameHolder é quem pode usar um nome reservado: basta um dos dois bater. Zero não bate com nada.
type NameHolder struct{ ProfileID, UserID uint64 }

// UsernameReserved diz se o username está reservado para outro. Também trava o nome até o fim da
// transação, para duas pessoas não o pegarem ao mesmo tempo.
func UsernameReserved(username string, holder NameHolder, tx *gorm.DB) (bool, error) {
	lc := strings.ToLower(username)
	if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "username:"+lc).Error; err != nil {
		return false, err
	}
	var n int64
	err := tx.Model(&_db.NameReservation{}).
		Where("namespace = ? AND lc_name = ? AND expires_at > now()", UsernameNamespace, lc).
		Where("profile_id IS DISTINCT FROM ? AND user_id IS DISTINCT FROM ?", holder.ProfileID, holder.UserID).
		Count(&n).Error
	return n > 0, err
}

// ReserveUsername reserva o username para holder, a partir de agora.
func ReserveUsername(username string, holder NameHolder, tx *gorm.DB) error {
	r := _db.NameReservation{Namespace: UsernameNamespace, LcName: strings.ToLower(username), ExpiresAt: time.Now().AddDate(0, NameReservationMonths, 0)}
	if holder.ProfileID != 0 {
		r.ProfileID = &holder.ProfileID
	}
	if holder.UserID != 0 {
		r.UserID = &holder.UserID
	}
	return tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&r).Error
}
