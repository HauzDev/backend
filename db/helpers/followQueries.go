package db_helpers

import (
	"strings"

	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
)

// FollowListItem é o perfil exibido nas listas de seguidores e de seguidos.
type FollowListItem struct {
	Username     string  `json:"username"`
	Name         *string `json:"name,omitempty"`
	Verification string  `json:"verification,omitempty"`
	Avatar       string  `json:"avatar,omitempty"`
	IsPrivate    bool    `json:"is_private"`

	AffiliatedBy *string `gorm:"-" json:"affiliated_by,omitempty"`
	ProfileID    uint64  `json:"-"`
}

// CountProfileFollows conta os seguidores e os seguidos (apenas seguimentos aceitos) do perfil.
func CountProfileFollows(profileID uint64, tx *gorm.DB) (followers int64, following int64, err error) {
	if err = getWriteDB(tx).Model(&_db.ProfileFollow{}).Where("following_id = ? AND status = ?", profileID, "accepted").Count(&followers).Error; err != nil {
		return 0, 0, err
	}
	err = getWriteDB(tx).Model(&_db.ProfileFollow{}).Where("follower_id = ? AND status = ?", profileID, "accepted").Count(&following).Error
	return followers, following, err
}

// ListProfileFollowers lista quem segue o perfil, do seguimento mais recente para o mais antigo.
func ListProfileFollowers(profileID, viewerID uint64, search string, page, limit int, tx *gorm.DB) ([]FollowListItem, error) {
	q := getWriteDB(tx).Table("profile_follows AS f").
		Joins("JOIN profiles p ON p.id = f.follower_id").
		Where("f.following_id = ?", profileID)
	return scanFollowList(q, viewerID, search, page, limit)
}

// ListProfileFollows lista quem o perfil segue, do seguimento mais recente para o mais antigo.
func ListProfileFollows(profileID, viewerID uint64, search string, page, limit int, tx *gorm.DB) ([]FollowListItem, error) {
	q := getWriteDB(tx).Table("profile_follows AS f").
		Joins("JOIN profiles p ON p.id = f.following_id").
		Where("f.follower_id = ?", profileID)
	return scanFollowList(q, viewerID, search, page, limit)
}

// scanFollowList filtra por nome ou username (search) e omite organizações suspensas e perfis com bloqueio (em qualquer sentido) com o visitante.
func scanFollowList(q *gorm.DB, viewerID uint64, search string, page, limit int) ([]FollowListItem, error) {
	if search != "" {
		// Curingas do LIKE digitados pelo usuário valem como texto.
		pattern := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(strings.ToLower(search)) + "%"
		q = q.Where("(p.lc_username LIKE ? OR LOWER(p.name) LIKE ?)", pattern, pattern)
	}
	out := make([]FollowListItem, 0)
	err := q.Select("p.id AS profile_id, p.username, p.name, p.verification, p.is_private, p.avatar").
		Where("f.status = ?", "accepted").
		Where("NOT EXISTS (SELECT 1 FROM profile_blocks b WHERE (b.blocker_id = ? AND b.blocked_id = p.id) OR (b.blocker_id = p.id AND b.blocked_id = ?))", viewerID, viewerID).
		Where("NOT EXISTS (SELECT 1 FROM organizations o WHERE o.profile_id = p.id AND o.suspended_at IS NOT NULL AND (o.suspended_until IS NULL OR o.suspended_until > now()))").
		Order("f.created_at DESC, p.id DESC").Offset(page * limit).Limit(limit).Scan(&out).Error
	if err != nil {
		return nil, err
	}
	ids := make([]uint64, len(out))
	for i := range out {
		ids[i] = out[i].ProfileID
	}
	affiliations, err := GetProfileAffiliations(ids, q.Session(&gorm.Session{NewDB: true}))
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].AffiliatedBy = affiliations[out[i].ProfileID]
	}
	return out, nil
}
