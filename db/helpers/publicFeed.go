package db_helpers

import (
	"sync"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	. "hauz.dev/api/db/tables"
)

const (
	// PublicTopLimit: máximo de itens que visitantes não logados recebem em perfis, comunidades, canais e comentários.
	PublicTopLimit = 5
	// PublicFeedSize, PublicFeedWindow e PublicFeedTTL: feed geral dos não logados.
	PublicFeedSize   = 19
	PublicFeedWindow = 24 * time.Hour
	PublicFeedTTL    = 2 * time.Hour
)

// PostVoteScore é UPVOTE - DOWNVOTE de posts.id, para ordenar por votos.
const PostVoteScore = "((SELECT COUNT(*) FROM post_likes l WHERE l.post_id = posts.id AND l.type = 'UPVOTE') - (SELECT COUNT(*) FROM post_likes l WHERE l.post_id = posts.id AND l.type = 'DOWNVOTE'))"

func preloadPostCards(q *gorm.DB) *gorm.DB {
	return q.Preload("Fragments").Preload("Fragments.Options").Preload("Profile").
		Preload("Parent").Preload("Parent.Profile").Preload("Parent.Community").Preload("Parent.CommunityChannel").
		Preload("Parent.Fragments").Preload("Parent.Fragments.Options")
}

// topVisible varre q em blocos, por votos, e devolve até limit posts visíveis ao visitante (viewer nil).
func topVisible(q *gorm.DB, viewer *Profile, limit int, db *gorm.DB) ([]Post, error) {
	out := make([]Post, 0, limit)
	const chunkSize, maxScan = 50, 500
	for offset := 0; offset < maxScan && len(out) < limit; offset += chunkSize {
		var chunk []Post
		err := preloadPostCards(q.Session(&gorm.Session{})).
			Order(PostVoteScore + " DESC").Order("posts.created_at DESC").Order("posts.id DESC").
			Offset(offset).Limit(chunkSize).Find(&chunk).Error
		if err != nil {
			return nil, err
		}
		for _, p := range FilterVisiblePosts(chunk, viewer, db) {
			if len(out) < limit {
				out = append(out, p)
			}
		}
		if len(chunk) < chunkSize {
			break
		}
	}
	return out, nil
}

// TopPublicProfilePosts: as mais votadas de um perfil público (type: "", "post" ou "comment").
func TopPublicProfilePosts(target *Profile, kind, scope string, data *gorm.DB) ([]Post, error) {
	db := getReadDB(data)
	if ok, err := CanSeeProfileContent(target, 0, db); err != nil || !ok {
		return nil, err
	}
	q := db.Model(&Post{}).Where("posts.profile_id = ? AND posts.deleted = ?", target.ID, false)
	switch kind {
	case "post":
		q = q.Where("posts.parent_id IS NULL")
	case "comment":
		q = q.Where("posts.parent_id IS NOT NULL")
	}
	return topVisible(ProfilePostScope(q, scope), nil, PublicTopLimit, db)
}

// TopPublicCommunityPosts: as mais votadas de uma comunidade PUBLIC (ou de um canal dela, channelID != 0).
// gorm.ErrRecordNotFound se a comunidade ou o canal não for público.
func TopPublicCommunityPosts(community *Community, channelID uint64, data *gorm.DB) ([]Post, error) {
	db := getReadDB(data)
	if community == nil || community.Visibility != db_enums.CommunityVisibilityTypePublic {
		return nil, gorm.ErrRecordNotFound
	}
	if ok, err := CanProfileAccessCommunityMetadata(community, nil, db); err != nil || !ok {
		if err == nil {
			err = gorm.ErrRecordNotFound
		}
		return nil, err
	}
	channels, err := ListCommunityChannels(community, nil, db)
	if err != nil {
		return nil, err
	}
	var ids []uint64
	for _, ch := range channels {
		if ch.Type == db_enums.CommunityChannelTypeForum && ProfileHasPermissionCommunity(ch.Permissions, db_enums.CommunityPermViewChannels) &&
			(channelID == 0 || channelID == ch.ID) {
			ids = append(ids, ch.ID)
		}
	}
	if len(ids) == 0 {
		if channelID != 0 {
			return nil, gorm.ErrRecordNotFound
		}
		return []Post{}, nil
	}
	q := db.Model(&Post{}).Where("posts.deleted = ? AND posts.community_id = ? AND posts.community_channel_id IN ?", false, community.ID, ids).
		Where(notCommentCond)
	return topVisible(q, nil, PublicTopLimit, db)
}

// TopPositiveComments: até 5 comentários visíveis ao visitante com mais votos, só os de saldo positivo.
func TopPositiveComments(postID uint64, viewer *Profile, data *gorm.DB) ([]Post, error) {
	db := getReadDB(data)
	q := db.Model(&Post{}).
		Where("posts.parent_id = ? AND posts.deleted = ? AND posts.type = ?", postID, false, db_enums.PostTypePost).
		Where(PostVoteScore + " > 0")
	return topVisible(q, viewer, PublicTopLimit, db)
}

var publicFeed struct {
	sync.Mutex
	posts   []Post
	builtAt time.Time
}

// GetPublicFeed: feed geral dos não logados. Só posts públicos, os 19 mais votados das últimas 24h,
// recalculado no máximo a cada 2h e compartilhado por todos os visitantes.
func GetPublicFeed(data *gorm.DB) ([]Post, error) {
	publicFeed.Lock()
	defer publicFeed.Unlock()
	if publicFeed.posts != nil && time.Since(publicFeed.builtAt) < PublicFeedTTL {
		return publicFeed.posts, nil
	}
	db := getReadDB(data)
	q := db.Model(&Post{}).
		Where("posts.deleted = ? AND posts.created_at >= ?", false, time.Now().Add(-PublicFeedWindow)).
		Where("(posts.parent_id IS NULL OR posts.type IN ?)", []db_enums.PostType{db_enums.PostTypeRepost, db_enums.PostTypeQuote}).
		Where(notAppProfilePostCond)
	posts, err := topVisible(q, nil, PublicFeedSize, db)
	if err != nil {
		if publicFeed.posts != nil {
			return publicFeed.posts, nil // falhou: mantém o cache anterior
		}
		return nil, err
	}
	publicFeed.posts, publicFeed.builtAt = posts, time.Now()
	return posts, nil
}
