package db_helpers

import (
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// AttachActiveMembers preenche quantos membros publicaram ou visitaram cada comunidade na última semana.
func AttachActiveMembers(communities []_db.Community, data *gorm.DB) error {
	since := time.Now().AddDate(0, 0, -7)
	for i := range communities {
		var n int64
		id := communities[i].ID
		err := getReadDB(data).Raw(`SELECT COUNT(*) FROM community_members m WHERE m.community_id = ? AND m.status = ? AND (
			EXISTS (SELECT 1 FROM posts p WHERE p.community_id = m.community_id AND p.profile_id = m.profile_id AND p.created_at > ?)
			OR EXISTS (SELECT 1 FROM telemetry_events t WHERE t.profile_id = m.profile_id AND t.created_at > ? AND (
				(t.target_type = ? AND t.target_id = m.community_id)
				OR (t.target_type = ? AND t.target_id IN (SELECT id FROM community_channels WHERE community_id = m.community_id)))))`,
			id, db_enums.CommunityMemberStatusTypeActive, since, since, TelemetryCommunity, TelemetryChannel).Scan(&n).Error
		if err != nil {
			return err
		}
		communities[i].ActiveMembers = &n
	}
	return nil
}
