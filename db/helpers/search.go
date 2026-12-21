package db_helpers

import (
	"strings"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	. "hauz.dev/api/db/tables"
)

const (
	// searchMaxScan: quantas postagens com o texto são conferidas, no máximo, atrás das visíveis.
	searchChunk, searchMaxScan = 50, 500
	// Texto da postagem: título, ou título e conteúdo de um fragmento.
	postTextCond = "(posts.title ILIKE ? OR EXISTS (SELECT 1 FROM post_fragments f WHERE f.post_id = posts.id AND (f.content ILIKE ? OR f.title ILIKE ?)))"
)

// SearchScope é o que pesquisar: o texto e, opcionalmente, só uma comunidade ou canal dela.
type SearchScope struct {
	Query     string
	Community string
	ChannelID uint64
}

// SearchPosts devolve as postagens mais recentes com o texto que o perfil pode ver (sem comentários nem reposts).
func SearchPosts(viewer *Profile, scope SearchScope, limit int, data *gorm.DB) ([]Post, error) {
	q := getReadDB(data).Model(&Post{}).Where(notCommentCond).Where("posts.type <> ?", db_enums.PostTypeRepost)
	return searchVisible(q, viewer, scope, limit, data)
}

// SearchComments devolve os comentários mais recentes com o texto que o perfil pode ver.
func SearchComments(viewer *Profile, scope SearchScope, limit int, data *gorm.DB) ([]Post, error) {
	q := getReadDB(data).Model(&Post{}).Where("posts.parent_id IS NOT NULL AND posts.type = ?", db_enums.PostTypePost)
	return searchVisible(q, viewer, scope, limit, data)
}

func searchVisible(q *gorm.DB, viewer *Profile, scope SearchScope, limit int, data *gorm.DB) ([]Post, error) {
	pattern := "%" + EscapeLike(scope.Query) + "%"
	if scope.Community != "" {
		q = q.Where("posts.community_id = (SELECT id FROM communities WHERE lc_name = ?)", strings.ToLower(scope.Community))
	}
	if scope.ChannelID != 0 {
		q = q.Where("posts.community_channel_id = ?", scope.ChannelID)
	}
	q = q.Where("posts.deleted = ?", false).Where(postTextCond, pattern, pattern, pattern)
	db := getReadDB(data)
	out := make([]Post, 0, limit)
	for offset := 0; offset < searchMaxScan && len(out) < limit; offset += searchChunk {
		var chunk []Post
		err := preloadPostCards(q.Session(&gorm.Session{})).
			Order("posts.created_at DESC").Order("posts.id DESC").
			Offset(offset).Limit(searchChunk).Find(&chunk).Error
		if err != nil {
			return nil, err
		}
		for _, p := range FilterVisiblePosts(chunk, viewer, db) {
			if len(out) < limit {
				p.Thread = nil // O resultado é só o que foi encontrado.
				out = append(out, p)
			}
		}
		if len(chunk) < searchChunk {
			break
		}
	}
	return out, nil
}

// SearchProfiles procura por username ou nome; omite organizações suspensas e perfis com bloqueio
// (em qualquer sentido) com o visitante. Quem começa com o texto vem primeiro.
func SearchProfiles(viewerID uint64, query string, limit int, data *gorm.DB) ([]FollowListItem, error) {
	db := getReadDB(data)
	escaped := EscapeLike(strings.ToLower(query))
	out := make([]FollowListItem, 0)
	q := db.Table("profiles AS p")
	// App só encontra quem interagiu com as postagens dele ou divide uma comunidade com ele.
	isApp, err := IsAppProfile(viewerID, db)
	if err != nil {
		return nil, err
	}
	if isApp {
		q = q.Where(`(p.id = ? OR EXISTS (SELECT 1 FROM community_members a JOIN community_members b ON b.community_id = a.community_id
			WHERE a.profile_id = ? AND a.status = 'Active' AND b.profile_id = p.id AND b.status = 'Active')
			OR EXISTS (SELECT 1 FROM posts c JOIN posts o ON o.id = c.parent_id WHERE o.profile_id = ? AND c.profile_id = p.id)
			OR EXISTS (SELECT 1 FROM post_likes l JOIN posts o ON o.id = l.post_id WHERE o.profile_id = ? AND l.profile_id = p.id))`,
			viewerID, viewerID, viewerID, viewerID)
	}
	err = q.
		Select("p.id AS profile_id, p.username, p.name, p.verification, p.is_private, p.avatar").
		Where("(p.lc_username LIKE ? OR LOWER(p.name) LIKE ?)", "%"+escaped+"%", "%"+escaped+"%").
		Where("NOT EXISTS (SELECT 1 FROM profile_blocks b WHERE (b.blocker_id = ? AND b.blocked_id = p.id) OR (b.blocker_id = p.id AND b.blocked_id = ?))", viewerID, viewerID).
		Where("NOT EXISTS (SELECT 1 FROM organizations o WHERE o.profile_id = p.id AND o.suspended_at IS NOT NULL AND (o.suspended_until IS NULL OR o.suspended_until > now()))").
		Order(gorm.Expr("CASE WHEN p.lc_username LIKE ? THEN 0 ELSE 1 END, p.lc_username", escaped+"%")).
		Limit(limit).Scan(&out).Error
	if err != nil {
		return nil, err
	}
	ids := make([]uint64, len(out))
	for i := range out {
		ids[i] = out[i].ProfileID
	}
	affiliations, err := GetProfileAffiliations(ids, db)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].AffiliatedBy = affiliations[out[i].ProfileID]
	}
	return out, nil
}
