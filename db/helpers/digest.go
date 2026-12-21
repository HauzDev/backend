package db_helpers

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

const (
	// DigestEvery é o tempo sem abrir o site (e sem outro resumo) para mandar o resumo.
	DigestEvery = 14 * 24 * time.Hour
	// DigestPosts é quantas postagens vão no resumo.
	DigestPosts = 5
	// digestWindow é até onde olhamos para trás atrás de postagens.
	digestWindow = 30 * 24 * time.Hour
)

// DigestRecipient é quem vai receber o resumo.
type DigestRecipient struct {
	UserID    uint64
	Email     string
	ProfileID uint64
	Username  string
	LastSeen  time.Time
}

// ListDigestRecipients: contas com e-mail confirmado e perfil, que não cancelaram o resumo, sem suspensão em
// vigor, que não abrem o site há DigestEvery e não receberam resumo nesse tempo.
func ListDigestRecipients(now time.Time, limit int, tx *gorm.DB) ([]DigestRecipient, error) {
	var out []DigestRecipient
	cutoff := now.Add(-DigestEvery)
	err := getWriteDB(tx).Raw(`
		SELECT u.id AS user_id, u.email, p.id AS profile_id, p.username,
		       COALESCE((SELECT MAX(s.last_used) FROM sessions s WHERE s.user_id = u.id), u.created_at) AS last_seen
		  FROM users u
		  JOIN profiles p ON p.id = u.profile_id
		  LEFT JOIN user_settings st ON st.user_id = u.id
		 WHERE u.email_verified = true
		   AND COALESCE(st.email_digest, true)
		   AND (st.digest_sent_at IS NULL OR st.digest_sent_at < @cutoff)
		   AND COALESCE((SELECT MAX(s.last_used) FROM sessions s WHERE s.user_id = u.id), u.created_at) < @cutoff
		   AND u.created_at < @cutoff
		   AND NOT EXISTS (SELECT 1 FROM user_punishments up WHERE up.user_id = u.id AND up.type IN @punishments
		                    AND up.revoked_at IS NULL AND (up.expires_at IS NULL OR up.expires_at > @now))
		 ORDER BY u.id LIMIT @limit`,
		map[string]any{"cutoff": cutoff, "now": now, "limit": limit,
			"punishments": []db_enums.PunishmentType{db_enums.PunishmentSuspend, db_enums.PunishmentBan}}).Scan(&out).Error
	return out, err
}

// MarkDigestSent anota o envio (cria as configurações se faltarem).
func MarkDigestSent(userID uint64, at time.Time, tx *gorm.DB) error {
	if _, err := GetUserSettings(userID, tx); err != nil {
		return err
	}
	return getWriteDB(tx).Model(&_db.UserSettings{}).Where("user_id = ?", userID).Update("digest_sent_at", at).Error
}

// ListDigestPosts escolhe as postagens que mais podem interessar ao perfil entre as publicadas desde que ele
// saiu: das contas e comunidades com que ele mais interage, depois as mais votadas. Respeita bloqueios,
// silenciados e a visibilidade de cada postagem.
func ListDigestPosts(profileID uint64, since time.Time, tx *gorm.DB) ([]_db.Post, error) {
	db := getWriteDB(tx)
	if floor := time.Now().Add(-digestWindow); since.Before(floor) {
		since = floor
	}
	affinity, err := GetAffinity(profileID, db)
	if err != nil {
		affinity = nil
	}
	blocked, err := BlockedBetweenIDs(profileID, db)
	if err != nil {
		return nil, err
	}
	blocked = append(blocked, profileID)
	var posts []_db.Post
	q := excludeFeedMuted(db.Model(&_db.Post{}), profileID).
		Where("posts.deleted = false AND posts.type = 'POST' AND posts.parent_id IS NULL AND posts.created_at > ?", since).
		Where("posts.profile_id NOT IN ?", blocked).
		Where("NOT EXISTS (SELECT 1 FROM profile_post_histories h WHERE h.profile_id = ? AND h.post_id = posts.id)", profileID).
		Select("posts.*, (SELECT COUNT(*) FROM post_likes WHERE post_likes.post_id = posts.id AND post_likes.type = 'UPVOTE') AS feed_score, ? AS affinity", affinity.orderExpr()).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "affinity"}, Desc: true}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "feed_score"}, Desc: true}).
		Order("posts.created_at DESC").
		Preload("Fragments").Preload("Profile").Preload("Community").
		Limit(DigestPosts * 6)
	if err := q.Find(&posts).Error; err != nil {
		return nil, err
	}
	posts = FilterVisiblePosts(posts, &_db.Profile{HiddenTableID: _db.HiddenTableID{ID: profileID}}, db)
	if len(posts) > DigestPosts {
		posts = posts[:DigestPosts]
	}
	return posts, nil
}

// UnsubscribeDigestByEmail cancela o resumo das contas com esse e-mail; retorna quantas mudaram.
func UnsubscribeDigestByEmail(email string, tx *gorm.DB) (int64, error) {
	db := getWriteDB(tx)
	res := db.Exec(`UPDATE user_settings SET email_digest = false
		WHERE email_digest AND user_id IN (SELECT id FROM users WHERE lower(email) = lower(?))`, email)
	if res.Error != nil {
		return 0, res.Error
	}
	n := res.RowsAffected
	// Quem ainda não tem linha de configurações: cria já cancelado.
	res = db.Exec(`INSERT INTO user_settings (user_id, email_digest)
		SELECT id, false FROM users WHERE lower(email) = lower(?) ON CONFLICT DO NOTHING`, email)
	return n + res.RowsAffected, res.Error
}
