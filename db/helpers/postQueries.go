package db_helpers

import (
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// LockReporter trava por denunciante (advisory lock da transação), para duas requisições
// simultâneas não criarem duas denúncias.
func LockReporter(reporterID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Exec("SELECT pg_advisory_xact_lock(?)", int64(reporterID)).Error
}

// CountOpenReportsForTarget conta denúncias abertas do mesmo denunciante para o mesmo alvo.
func CountOpenReportsForTarget(report *_db.Report, tx *gorm.DB) (int64, error) {
	q := getWriteDB(tx).Model(&_db.Report{}).Where("reporter_id = ? AND target_type = ? AND status = ?", report.ReporterID, report.TargetType, db_enums.ReportStatusOpen)
	if report.TargetType == db_enums.ReportTargetPost {
		q = q.Where("post_id = ?", report.PostID)
	} else {
		q = q.Where("profile_id = ?", report.ProfileID)
	}
	var n int64
	err := q.Count(&n).Error
	return n, err
}

// InsertReport grava a denúncia.
func InsertReport(report *_db.Report, tx *gorm.DB) error {
	return getWriteDB(tx).Create(report).Error
}

// GetProfileRow devolve o perfil pelo ID sem regras de visibilidade; ID == 0 se não existir.
func GetProfileRow(id uint64, tx *gorm.DB) (*_db.Profile, error) {
	var p _db.Profile
	err := getWriteDB(tx).Where("id = ?", id).Limit(1).Find(&p).Error
	return &p, err
}

// GetPostWithFragments devolve a postagem (mesmo removida) com fragmentos, opções e perfil; ID == 0 se não existir.
func GetPostWithFragments(id uint64, tx *gorm.DB) (*_db.Post, error) {
	var post _db.Post
	err := getWriteDB(tx).Preload("Fragments").Preload("Fragments.Options").Preload("Profile").Where("id = ?", id).Limit(1).Find(&post).Error
	return &post, err
}

// UpdatePostByID aplica alterações na postagem pelo ID.
func UpdatePostByID(postID uint64, updates map[string]interface{}, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.Post{}).Where("id = ?", postID).Updates(updates).Error
}

// ReplacePostFragments troca todos os fragmentos da postagem.
func ReplacePostFragments(postID uint64, fragments []_db.PostFragment, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if err := db.Where("post_id = ?", postID).Delete(&_db.PostFragment{}).Error; err != nil {
		return err
	}
	for i := range fragments {
		fragments[i].PostID = postID
	}
	return db.Create(&fragments).Error
}

// SavePost grava a postagem inteira.
func SavePost(post *_db.Post, tx *gorm.DB) error {
	return getWriteDB(tx).Save(post).Error
}

// ListPostComments lista os comentários da postagem, com perfil e fragmentos: primeiro os do autor
// dela, depois os que ele respondeu (em qualquer nível), depois os demais; em cada grupo, do mais antigo.
func ListPostComments(postID, authorID uint64, page, limit int, tx *gorm.DB) ([]_db.Post, error) {
	var comments []_db.Post
	order := clause.Expr{SQL: `CASE WHEN posts.profile_id = ? THEN 0 WHEN EXISTS (
		WITH RECURSIVE below AS (
			SELECT c.id, c.profile_id, c.deleted FROM posts c WHERE c.parent_id = posts.id AND c.type = 'POST'
			UNION ALL SELECT n.id, n.profile_id, n.deleted FROM posts n JOIN below ON n.parent_id = below.id WHERE n.type = 'POST'
		) SELECT 1 FROM below WHERE below.profile_id = ? AND NOT below.deleted
	) THEN 1 ELSE 2 END, posts.created_at ASC, posts.id ASC`, Vars: []interface{}{authorID, authorID}}
	err := getWriteDB(tx).Where("parent_id = ? AND deleted = false AND type = ?", postID, db_enums.PostTypePost).
		Preload("Profile").Preload("Fragments").Preload("Fragments.Options").
		Clauses(clause.OrderBy{Expression: order}).Offset(page * limit).Limit(limit).Find(&comments).Error
	return comments, err
}

// PostExistsNotDeleted informa se a postagem existe e não foi apagada.
func PostExistsNotDeleted(id uint64, tx *gorm.DB) (bool, error) {
	var n int64
	err := getWriteDB(tx).Table("posts").Where("id = ? AND deleted = false", id).Count(&n).Error
	return n > 0, err
}

func orgAccessIDs(tx *gorm.DB, query string, args ...interface{}) ([]uint64, error) {
	var found []uint64
	err := getWriteDB(tx).Raw(query, args...).Scan(&found).Error
	return found, err
}

// CommunityIDsByName devolve o ID da comunidade pelo nome (vazio se não existir).
func CommunityIDsByName(name string, tx *gorm.DB) ([]uint64, error) {
	return orgAccessIDs(tx, "SELECT id FROM communities WHERE lc_name = ?", strings.ToLower(strings.TrimSpace(name)))
}

// PostCommunityTargets devolve comunidades e canais da postagem e da postagem citada/repostada por ela.
func PostCommunityTargets(postID uint64, tx *gorm.DB) (communities, channels []uint64, err error) {
	channels, err = orgAccessIDs(tx, `SELECT community_channel_id FROM posts WHERE community_channel_id IS NOT NULL AND
		(id = ? OR id = (SELECT parent_id FROM posts WHERE id = ?))`, postID, postID)
	if err != nil {
		return nil, nil, err
	}
	communities, err = orgAccessIDs(tx, `SELECT community_id FROM posts WHERE community_id IS NOT NULL AND
		(id = ? OR id = (SELECT parent_id FROM posts WHERE id = ?))`, postID, postID)
	return communities, channels, err
}

// EventCommunityTargets devolve comunidades e canais da postagem do evento (fragmento).
func EventCommunityTargets(fragmentID uint64, tx *gorm.DB) (communities, channels []uint64, err error) {
	communities, err = orgAccessIDs(tx, "SELECT p.community_id FROM posts p JOIN post_fragments f ON f.post_id = p.id WHERE f.id = ? AND p.community_id IS NOT NULL", fragmentID)
	if err != nil {
		return nil, nil, err
	}
	channels, err = orgAccessIDs(tx, "SELECT p.community_channel_id FROM posts p JOIN post_fragments f ON f.post_id = p.id WHERE f.id = ? AND p.community_channel_id IS NOT NULL", fragmentID)
	return communities, channels, err
}
