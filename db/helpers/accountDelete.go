package db_helpers

import (
	"errors"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

var (
	ErrAccountBanned     = errors.New("conta suspensa ou banida")
	ErrOwnsCommunities   = errors.New("é dono de comunidades")
	ErrOwnsOrganizations = errors.New("é o único dono de organizações")
)

// DeleteAccount apaga a conta e o perfil. Precisa rodar numa transação.
//   - O convite que a conta usou volta a ficar livre, sem código (convites sem dono mantêm o código por 7 dias).
//   - Os convites da conta são revogados (quem os usou precisa de um novo convite).
//   - Toda a árvore de convidados (diretos, convidados deles, ...) é deslogada.
func DeleteAccount(userID uint64, tx *gorm.DB) error {
	var user _db.User
	if err := tx.Raw("SELECT * FROM users WHERE id = ? FOR UPDATE", userID).Scan(&user).Error; err != nil {
		return err
	}
	if user.ID == 0 || user.ID == db_enums.DeletedUserID {
		return gorm.ErrRecordNotFound
	}
	banned, err := IsAccountBanned(userID, tx)
	if err != nil {
		return err
	}
	if banned {
		return ErrAccountBanned
	}

	if user.ProfileID != nil {
		var n int64
		if err := tx.Model(&_db.Community{}).Where("owner_id = ?", *user.ProfileID).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return ErrOwnsCommunities
		}
	}
	var soleOwned int64
	err = tx.Raw(`SELECT COUNT(*) FROM organization_member_roles mr
		JOIN organization_roles r ON r.id = mr.organization_role_id AND r.position = 0
		WHERE mr.member_id = ? AND NOT EXISTS (
			SELECT 1 FROM organization_member_roles o WHERE o.organization_role_id = r.id AND o.member_id <> mr.member_id)`, userID).Scan(&soleOwned).Error
	if err != nil {
		return err
	}
	if soleOwned > 0 {
		return ErrOwnsOrganizations
	}

	// UNION (sem ALL) para a recursão terminar mesmo se houver ciclo de convites.
	err = tx.Exec(`WITH RECURSIVE invited(id) AS (
			SELECT used_by_id FROM invites WHERE owned_by_id = ? AND used_by_id IS NOT NULL
			UNION
			SELECT i.used_by_id FROM invites i JOIN invited ON i.owned_by_id = invited.id WHERE i.used_by_id IS NOT NULL
		) DELETE FROM sessions WHERE user_id IN (SELECT id FROM invited)`, userID).Error
	if err != nil {
		return err
	}

	steps := []struct {
		sql  string
		args []interface{}
	}{
		{"DELETE FROM invites WHERE owned_by_id = ?", []interface{}{userID}},
		{`UPDATE invites SET used_by_id = NULL,
			code = CASE WHEN owned_by_id IS NULL THEN code ELSE '' END,
			code_expires_at = CASE WHEN owned_by_id IS NULL THEN now() + interval '7 days' END
			WHERE used_by_id = ?`, []interface{}{userID}},
		// Registros que não podem sumir passam para a "conta excluída".
		{"UPDATE community_audit_logs SET author_id = ? WHERE author_id = ?", []interface{}{db_enums.DeletedUserID, userID}},
		{"UPDATE organization_audit_logs SET author_id = ? WHERE author_id = ?", []interface{}{db_enums.DeletedUserID, userID}},
		{"UPDATE platform_audit_logs SET author_id = ? WHERE author_id = ?", []interface{}{db_enums.DeletedUserID, userID}},
		{"UPDATE user_punishments SET punished_by = ? WHERE punished_by = ?", []interface{}{db_enums.DeletedUserID, userID}},
		{"UPDATE organization_requests SET reviewed_by = ? WHERE reviewed_by = ?", []interface{}{db_enums.DeletedUserID, userID}},
		{"UPDATE verification_requests SET reviewed_by = ? WHERE reviewed_by = ?", []interface{}{db_enums.DeletedUserID, userID}},
		{"UPDATE reports SET reporter_id = ? WHERE reporter_id = ?", []interface{}{db_enums.DeletedUserID, userID}},
	}
	for _, s := range steps {
		if err := tx.Exec(s.sql, s.args...).Error; err != nil {
			return err
		}
	}
	if err := tx.Delete(&_db.User{}, "id = ?", userID).Error; err != nil {
		return err
	}
	if user.ProfileID == nil {
		return nil
	}
	return DeleteProfile(*user.ProfileID, tx)
}

// DeleteProfile apaga o perfil (de conta ou de organização) e o que é dele. Precisa rodar numa transação.
func DeleteProfile(pid uint64, tx *gorm.DB) error {
	// Postagens com respostas viram um marcador vazio, para as respostas não virarem postagens soltas.
	withReplies := "SELECT p.id FROM posts p WHERE p.profile_id = ? AND EXISTS (SELECT 1 FROM posts c WHERE c.parent_id = p.id AND c.profile_id <> ?)"
	var keep []uint64
	if err := tx.Raw(withReplies, pid, pid).Scan(&keep).Error; err != nil {
		return err
	}
	if len(keep) > 0 {
		if err := tx.Exec("DELETE FROM post_fragments WHERE post_id IN ?", keep).Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE posts SET profile_id = ?, title = '', deleted = true, deleted_at = now() WHERE id IN ?", db_enums.DeletedProfileID, keep).Error; err != nil {
			return err
		}
	}
	return tx.Delete(&_db.Profile{}, "id = ?", pid).Error
}
