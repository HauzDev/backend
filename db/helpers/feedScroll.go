package db_helpers

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	. "hauz.dev/api/db/tables"
)

// feedScrollTTL: quanto uma rolagem parada ainda pode ser continuada sem repetir postagens.
const feedScrollTTL = 6 * time.Hour

// FeedScroll é o que uma rolagem de feed já entregou. O que veio de pedidos anteriores fica na tabela
// feed_served e é excluído no próprio SQL (nunca vira uma lista de IDs na memória); fresh guarda só o que
// este pedido consumiu e é gravado ao final. Um *FeedScroll nil é uma rolagem nova que não persiste nada.
type FeedScroll struct {
	profileID uint64
	scope     string
	resumed   bool
	fresh     []uint64
}

// OpenFeedScroll abre a rolagem de um perfil num feed (scope diferencia abas, comunidades e canais).
// page=0 começa outra; as demais continuam a atual, então o cliente nunca precisa dizer quais postagens já tem.
func OpenFeedScroll(profileID uint64, scope string, page int, data *gorm.DB) (*FeedScroll, error) {
	db := getWriteDB(data)
	cutoff := time.Now().Add(-feedScrollTTL)
	var err error
	if page == 0 {
		err = db.Where("profile_id = ? AND (scope = ? OR at < ?)", profileID, scope, cutoff).Delete(&FeedServed{}).Error
	} else {
		err = db.Where("profile_id = ? AND at < ?", profileID, cutoff).Delete(&FeedServed{}).Error
	}
	if err != nil {
		return nil, err
	}
	return &FeedScroll{profileID: profileID, scope: scope, resumed: page > 0}, nil
}

// add anota IDs como já consumidos neste pedido.
func (s *FeedScroll) add(ids ...uint64) {
	if s != nil {
		s.fresh = append(s.fresh, ids...)
	}
}

// empty: nada foi entregue ainda nesta rolagem.
func (s *FeedScroll) empty() bool {
	return s == nil || (!s.resumed && len(s.fresh) == 0)
}

// exclude tira da consulta o que a rolagem já consumiu: o que está gravado (por anti-join, usando o índice)
// e o que este pedido descartou. Repost cujo original foi consumido também sai, e o contrário.
func (s *FeedScroll) exclude(q *gorm.DB) *gorm.DB {
	if s == nil {
		return q
	}
	if s.resumed {
		q = q.Where("NOT EXISTS (SELECT 1 FROM feed_served fs WHERE fs.profile_id = ? AND fs.scope = ? AND fs.at > ? AND (fs.post_id = posts.id OR (posts.type = 'REPOST' AND fs.post_id = posts.parent_id)))",
			s.profileID, s.scope, time.Now().Add(-feedScrollTTL))
	}
	if len(s.fresh) > 0 {
		q = q.Where("posts.id NOT IN ? AND NOT (posts.type = 'REPOST' AND posts.parent_id IN ?)", s.fresh, s.fresh)
	}
	return q
}

// save grava o que este pedido consumiu. Uma falha só arrisca repetir postagens, então não derruba o pedido.
func (s *FeedScroll) save(data *gorm.DB) error {
	if s == nil || s.profileID == 0 || len(s.fresh) == 0 {
		return nil
	}
	now := time.Now()
	seen := make(map[uint64]bool, len(s.fresh))
	rows := make([]FeedServed, 0, len(s.fresh))
	for _, id := range s.fresh {
		if seen[id] {
			continue
		}
		seen[id] = true
		rows = append(rows, FeedServed{ProfileID: s.profileID, Scope: s.scope, PostID: id, At: now})
	}
	s.resumed = true // o próximo save/consulta deste objeto enxerga o que acabou de ser gravado
	s.fresh = nil
	return getWriteDB(data).Omit(clause.Associations).Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(&rows, 500).Error
}

// feedVisibleCond tira, no SQL, o que o perfil (@viewer) não pode ver: bloqueio nos dois sentidos, autor
// que é organização suspensa e perfil privado que ele não segue. O acesso às comunidades já vem das listas
// de canais visíveis. ProfileCanSeePost segue valendo, só que nas postagens escolhidas.
const feedVisibleCond = `NOT EXISTS (SELECT 1 FROM profile_blocks b WHERE (b.blocker_id = @viewer AND b.blocked_id = posts.profile_id) OR (b.blocker_id = posts.profile_id AND b.blocked_id = @viewer))
	AND NOT EXISTS (SELECT 1 FROM organizations o WHERE o.profile_id = posts.profile_id AND o.suspended_at IS NOT NULL AND (o.suspended_until IS NULL OR o.suspended_until > @now))
	AND (posts.community_id IS NOT NULL OR EXISTS (SELECT 1 FROM profiles ap WHERE ap.id = posts.profile_id AND (ap.is_private = false OR ap.id = @viewer OR EXISTS (SELECT 1 FROM profile_follows af WHERE af.follower_id = @viewer AND af.following_id = ap.id AND af.status = 'accepted'))))`

// excludeFeedInvisible aplica feedVisibleCond; a equipe da plataforma vê tudo (ProfileCanSeePost), então não filtra.
func excludeFeedInvisible(q *gorm.DB, viewer uint64, staff bool) *gorm.DB {
	if staff {
		return q
	}
	return q.Where(feedVisibleCond, map[string]any{"viewer": viewer, "now": time.Now()})
}

// hydrateFeedPosts troca os posts escolhidos (carregados só com o que a pontuação usa) pelos completos.
func hydrateFeedPosts(db *gorm.DB, posts []Post) ([]Post, error) {
	if len(posts) == 0 {
		return posts, nil
	}
	ids := make([]uint64, len(posts))
	for i := range posts {
		ids[i] = posts[i].ID
	}
	var full []Post
	if err := feedPreloadFull(db.Model(&Post{}).Where("posts.id IN ?", ids)).Find(&full).Error; err != nil {
		return nil, err
	}
	byID := make(map[uint64]Post, len(full))
	for i := range full {
		byID[full[i].ID] = full[i]
	}
	out := make([]Post, 0, len(posts))
	for i := range posts {
		if f, ok := byID[posts[i].ID]; ok {
			f.Reason = posts[i].Reason
			out = append(out, f)
		}
	}
	return out, nil
}

// feedPreloadLight é o que a pontuação precisa de cada candidata do pool.
func feedPreloadLight(q *gorm.DB) *gorm.DB {
	return q.Preload("Fragments").Preload("Profile")
}

// feedPreloadFull é o que a resposta mostra de cada postagem entregue.
func feedPreloadFull(q *gorm.DB) *gorm.DB {
	return q.Preload("Fragments").Preload("Fragments.Options").Preload("Profile").Preload("Community").Preload("CommunityChannel").
		Preload("Parent").Preload("Parent.Profile").Preload("Parent.Community").Preload("Parent.CommunityChannel").
		Preload("Parent.Fragments").Preload("Parent.Fragments.Options")
}
