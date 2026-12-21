package db_helpers

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	_db "hauz.dev/api/db/tables"
)

// MarkPostsSeen grava (ou atualiza a data de) postagens vistas pelo perfil.
func MarkPostsSeen(profileID uint64, postIDs []uint64, data *gorm.DB) error {
	if len(postIDs) == 0 {
		return nil
	}
	rows := make([]_db.ProfilePostHistory, 0, len(postIDs))
	for _, id := range postIDs {
		rows = append(rows, _db.ProfilePostHistory{ProfileID: profileID, PostID: id})
	}
	return getWriteDB(data).Omit(clause.Associations).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "profile_id"}, {Name: "post_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{"at": time.Now()}),
	}).Create(&rows).Error
}

// MarkSeenPosts preenche Post.Seen.
func MarkSeenPosts(posts []_db.Post, profileID uint64, data *gorm.DB) error {
	if len(posts) == 0 {
		return nil
	}
	ids := make([]uint64, len(posts))
	for i := range posts {
		ids[i] = posts[i].ID
	}
	var seen []uint64
	err := getReadDB(data).Model(&_db.ProfilePostHistory{}).Where("profile_id = ? AND post_id IN ?", profileID, ids).Pluck("post_id", &seen).Error
	if err != nil {
		return err
	}
	set := make(map[uint64]bool, len(seen))
	for _, id := range seen {
		set[id] = true
	}
	for i := range posts {
		posts[i].Seen = set[posts[i].ID]
	}
	return nil
}
