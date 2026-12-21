package db_helpers

import (
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	_db "hauz.dev/api/db/tables"
)

// FeedMuteInfo é um bloqueio de recomendação já com o nome do alvo, para a tela de configurações.
type FeedMuteInfo struct {
	Kind      string    `json:"kind"`
	Target    string    `json:"target"`              // nome da comunidade, id do canal ou username
	Name      string    `json:"name"`                // o que mostrar
	Community string    `json:"community,omitempty"` // só no canal
	CreatedAt time.Time `json:"created_at"`
}

// ResolveFeedMuteTarget acha o ID do alvo; 0 se ele não existe. target é o nome da comunidade, o ID do
// canal ou da postagem, ou o username.
func ResolveFeedMuteTarget(kind, target string, tx *gorm.DB) (uint64, error) {
	db := getWriteDB(tx)
	var id uint64
	switch kind {
	case _db.FeedMuteCommunity:
		err := db.Model(&_db.Community{}).Where("lc_name = ?", strings.ToLower(strings.TrimSpace(target))).Limit(1).Pluck("id", &id).Error
		return id, err
	case _db.FeedMuteProfile:
		err := db.Model(&_db.Profile{}).Where("lc_username = ?", strings.ToLower(strings.TrimSpace(target))).Limit(1).Pluck("id", &id).Error
		return id, err
	case _db.FeedMuteChannel, _db.FeedMutePost:
		n, err := strconv.ParseUint(target, 10, 64)
		if err != nil || n == 0 {
			return 0, nil
		}
		table := "community_channels"
		if kind == _db.FeedMutePost {
			table = "posts"
		}
		err = db.Table(table).Where("id = ?", n).Limit(1).Pluck("id", &id).Error
		return id, err
	}
	return 0, nil
}

// AddFeedMute guarda o pedido (repetir não faz nada).
func AddFeedMute(profileID uint64, kind string, targetID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Clauses(clause.OnConflict{DoNothing: true}).
		Create(&_db.FeedMute{ProfileID: profileID, Kind: kind, TargetID: targetID, CreatedAt: time.Now()}).Error
}

// RemoveFeedMute desfaz o pedido.
func RemoveFeedMute(profileID uint64, kind string, targetID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Where("profile_id = ? AND kind = ? AND target_id = ?", profileID, kind, targetID).Delete(&_db.FeedMute{}).Error
}

// ListFeedMutes lista o que o perfil pediu para não ver (sem as postagens, que não têm tela).
func ListFeedMutes(profileID uint64, tx *gorm.DB) ([]FeedMuteInfo, error) {
	db := getWriteDB(tx)
	var rows []struct {
		Kind      string
		Target    string
		Name      string
		Community string
		CreatedAt time.Time
	}
	err := db.Raw(`
		SELECT m.kind, c.name AS target, c.name AS name, '' AS community, m.created_at
		  FROM feed_mutes m JOIN communities c ON c.id = m.target_id
		 WHERE m.profile_id = @p AND m.kind = 'COMMUNITY'
		UNION ALL
		SELECT m.kind, CAST(ch.id AS varchar) AS target, ch.name AS name, c.name AS community, m.created_at
		  FROM feed_mutes m JOIN community_channels ch ON ch.id = m.target_id JOIN communities c ON c.id = ch.community_id
		 WHERE m.profile_id = @p AND m.kind = 'CHANNEL'
		UNION ALL
		SELECT m.kind, p.username AS target, p.username AS name, '' AS community, m.created_at
		  FROM feed_mutes m JOIN profiles p ON p.id = m.target_id
		 WHERE m.profile_id = @p AND m.kind = 'PROFILE'
		ORDER BY created_at DESC LIMIT 500`, map[string]any{"p": profileID}).Scan(&rows).Error
	out := make([]FeedMuteInfo, 0, len(rows))
	for _, r := range rows {
		out = append(out, FeedMuteInfo(r))
	}
	return out, err
}

// feedMuteCond tira do feed o que o perfil (?) pediu para não ver.
const feedMuteCond = ` AND posts.profile_id NOT IN (SELECT target_id FROM feed_mutes WHERE profile_id = @viewer AND kind = 'PROFILE')
	AND posts.id NOT IN (SELECT target_id FROM feed_mutes WHERE profile_id = @viewer AND kind = 'POST')
	AND (posts.community_id IS NULL OR posts.community_id NOT IN (SELECT target_id FROM feed_mutes WHERE profile_id = @viewer AND kind = 'COMMUNITY'))
	AND (posts.community_channel_id IS NULL OR posts.community_channel_id NOT IN (SELECT target_id FROM feed_mutes WHERE profile_id = @viewer AND kind = 'CHANNEL'))`

// excludeFeedMuted aplica feedMuteCond a uma consulta de feed.
func excludeFeedMuted(q *gorm.DB, viewer uint64) *gorm.DB {
	return q.Where(feedMuteCond[len(" AND "):], map[string]any{"viewer": viewer})
}
