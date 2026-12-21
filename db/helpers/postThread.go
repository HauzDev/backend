package db_helpers

import (
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// maxThreadSize limita quantos comentários acompanham uma postagem.
const maxThreadSize = 20

// AttachAuthorLine preenche "thread" do comentário com a linha de respostas que vai dele até a
// última do autor da postagem comentada. As apagadas saem, sem interromper a linha.
func AttachAuthorLine(comment *_db.Post, authorID uint64, profile *_db.Profile, db *gorm.DB) error {
	var ids []uint64
	// Sobe da última resposta do autor até o comentário.
	err := db.Raw(`WITH RECURSIVE below AS (
			SELECT id, parent_id, profile_id, deleted FROM posts WHERE parent_id = ? AND type = 'POST'
			UNION ALL SELECT n.id, n.parent_id, n.profile_id, n.deleted FROM posts n JOIN below ON n.parent_id = below.id WHERE n.type = 'POST'
		), line AS (
			(SELECT id, parent_id FROM below WHERE profile_id = ? AND NOT deleted ORDER BY id DESC LIMIT 1)
			UNION ALL SELECT b.id, b.parent_id FROM below b JOIN line ON b.id = line.parent_id
		) SELECT id FROM line ORDER BY id LIMIT ?`, comment.ID, authorID, maxThreadSize).Scan(&ids).Error
	if err != nil || len(ids) == 0 {
		return err
	}
	var line []_db.Post
	err = preloadPostCards(db.Model(&_db.Post{})).Preload("Community").Preload("CommunityChannel").
		Where("posts.id IN ? AND posts.deleted = ?", ids, false).Order("posts.id ASC").Find(&line).Error
	if err != nil {
		return err
	}
	comment.Thread = FilterVisiblePosts(line, profile, db)
	return nil
}

// AttachThread preenche "thread" com os comentários do autor da postagem e de quem o perfil segue,
// cada um logo depois daquele a que responde. Só entra quem responde à postagem ou a outro da
// sequência; um apagado sai sem interromper os seguintes. Comentários e reposts não têm "thread".
func AttachThread(post *_db.Post, profile *_db.Profile, db *gorm.DB) {
	if post.Type == db_enums.PostTypeRepost || (post.Type == db_enums.PostTypePost && post.ParentID != nil) {
		return
	}
	var viewerID uint64
	if profile != nil {
		viewerID = profile.ID
	}
	var found []_db.Post
	var walk func(parentID uint64) error
	walk = func(parentID uint64) error {
		var replies []_db.Post
		err := preloadPostCards(db.Model(&_db.Post{})).Preload("Community").Preload("CommunityChannel").
			Where("posts.parent_id = ? AND posts.type = ?", parentID, db_enums.PostTypePost).
			Where("posts.profile_id = ? OR posts.profile_id IN (SELECT following_id FROM profile_follows WHERE follower_id = ? AND status = 'accepted')", post.ProfileID, viewerID).
			Order("posts.id ASC").Limit(maxThreadSize).Find(&replies).Error
		if err != nil {
			return err
		}
		for _, reply := range replies {
			if len(found) >= maxThreadSize {
				break
			}
			if !reply.Deleted {
				found = append(found, reply)
			}
			if err := walk(reply.ID); err != nil {
				return err
			}
		}
		return nil
	}
	// Como nos contadores: numa falha a postagem só fica sem os comentários.
	if walk(post.ID) != nil || len(found) == 0 {
		return
	}
	post.Thread = FilterVisiblePosts(found, profile, db)
}
