package db_helpers

import (
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
)

// maxNotificationActors é quantas pessoas vêm identificadas em um aviso agrupado.
const maxNotificationActors = 3

// notificationGroup é o assunto do aviso: os do mesmo assunto viram um só na listagem. read_at entra na
// chave para os não lidos contarem só o que chegou desde a última leitura, e os já lidos continuarem
// agrupados como foram lidos.
const notificationGroup = `CASE WHEN type IN ('LIKE','REPOST','EVENT_ATTENDEE','FOLLOW','COMMUNITY_MEMBER')
	THEN concat_ws(':', type, action, post_id, event_id, community_name, COALESCE(read_at::text, ''))
	ELSE id::text END`

// MarkNotificationsRead marca como lidas as notificações do perfil (todas, se ids for vazio). Um id de
// um aviso agrupado marca o grupo inteiro.
func MarkNotificationsRead(profileID uint64, ids []uint64, tx *gorm.DB) error {
	db := getWriteDB(tx)
	q := db.Model(&_db.Notification{}).Where("profile_id = ? AND read_at IS NULL", profileID)
	if len(ids) > 0 {
		groups := db.Model(&_db.Notification{}).Select(notificationGroup).Where("profile_id = ? AND id IN ?", profileID, ids)
		q = q.Where("("+notificationGroup+") IN (?)", groups)
	}
	return q.Update("read_at", time.Now()).Error
}

// ListProfileNotifications lista as notificações do perfil, agrupadas por assunto. Cada item é o aviso
// mais recente do grupo, com a quantidade de pessoas (Count) e as últimas delas (Actors).
func ListProfileNotifications(profileID uint64, onlyUnread bool, page, limit int, tx *gorm.DB) ([]_db.Notification, error) {
	db := getWriteDB(tx)
	q := db.Model(&_db.Notification{}).Where("profile_id = ?", profileID)
	if onlyUnread {
		q = q.Where("read_at IS NULL")
	}
	var groups []struct {
		ID     uint64
		Count  int
		Actors string
	}
	err := q.Select(`(array_agg(id ORDER BY created_at DESC, id DESC))[1] AS id,
		count(DISTINCT actor_id) AS count,
		COALESCE(array_to_string((array_agg(actor_id ORDER BY created_at DESC, id DESC))[1:?], ','), '') AS actors`, maxNotificationActors).
		Group(notificationGroup).Order("max(created_at) DESC, max(id) DESC").
		Offset(page * limit).Limit(limit).Scan(&groups).Error
	if err != nil || len(groups) == 0 {
		return []_db.Notification{}, err
	}

	ids := make([]uint64, len(groups))
	var actorIDs []uint64
	grouped := make([][]uint64, len(groups))
	for i, g := range groups {
		ids[i] = g.ID
		if g.Count < 2 {
			continue
		}
		for _, raw := range strings.Split(g.Actors, ",") {
			if id, err := strconv.ParseUint(raw, 10, 64); err == nil {
				grouped[i] = append(grouped[i], id)
				actorIDs = append(actorIDs, id)
			}
		}
	}

	var rows []_db.Notification
	if err := db.Preload("Actor").Where("profile_id = ? AND id IN ?", profileID, ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	var profiles []_db.Profile
	if len(actorIDs) > 0 {
		if err := db.Where("id IN ?", actorIDs).Find(&profiles).Error; err != nil {
			return nil, err
		}
	}
	byID := map[uint64]_db.Notification{}
	for _, n := range rows {
		byID[n.ID] = n
	}
	actors := map[uint64]*_db.Profile{}
	for i := range profiles {
		actors[profiles[i].ID] = &profiles[i]
	}

	out := make([]_db.Notification, 0, len(groups))
	for i, g := range groups {
		n, ok := byID[g.ID]
		if !ok {
			continue
		}
		if g.Count > 1 {
			n.Count = g.Count
			for _, id := range grouped[i] {
				if actor := actors[id]; actor != nil {
					n.Actors = append(n.Actors, actor)
				}
			}
		}
		out = append(out, n)
	}
	items := make([]*_db.Notification, len(out))
	for i := range out {
		items[i] = &out[i]
	}
	return out, AttachNotificationContext(items, tx)
}

// CountUnreadNotifications conta os avisos não lidos, como aparecem na listagem (agrupados).
func CountUnreadNotifications(profileID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.Notification{}).Where("profile_id = ? AND read_at IS NULL", profileID).
		Select("count(DISTINCT (" + notificationGroup + "))").Scan(&n).Error
	return n, err
}

// DeleteReadNotifications apaga todas as notificações já lidas do perfil.
func DeleteReadNotifications(profileID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Where("profile_id = ? AND read_at IS NOT NULL", profileID).Delete(&_db.Notification{}).Error
}
