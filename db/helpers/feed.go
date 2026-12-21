package db_helpers

import (
	"errors"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	. "hauz.dev/api/db/tables"
)

// notCommentCond tira comentários (POST com parent) dos feeds: eles vão em "thread" da postagem
// (AttachThread). Repost e quote não são comentários. followedReplyCond: alguém que o perfil (?)
// segue comentou a postagem.
const (
	notCommentCond    = "(posts.parent_id IS NULL OR posts.type <> 'POST')"
	followedReplyCond = "EXISTS (SELECT 1 FROM posts r JOIN profile_follows rf ON rf.following_id = r.profile_id WHERE r.parent_id = posts.id AND r.type = 'POST' AND r.deleted = false AND rf.follower_id = ? AND rf.status = 'accepted')"
)

// Abas do feed inicial; "" é a "Para você".
const (
	FeedFollowing   = "following"
	FeedFriends     = "friends"
	FeedCommunities = "communities"
	FeedProfile     = "profile" // "Para você" só com postagens feitas fora de comunidade
)

// Os feeds não paginam por offset (a ordem muda entre um pedido e outro, o que repetiria ou pularia
// postagens): served é o que a rolagem já consumiu (tabela feed_served), que fica de fora no próprio
// SQL, e recebe o que este lote consumir. nil: começa do topo e não grava nada.
func BuildProfileFeedQuery(userId uint64, limit int, served *FeedScroll, data *gorm.DB) (*[]Post, error) {
	return BuildFeedTab(userId, "", limit, served, data)
}

// consume anota os candidatos em served, inclusive os que o perfil não pode ver (senão um lote só
// deles travaria o feed) e o original de cada repost, para ele não reaparecer.
func consume(served *FeedScroll, posts []Post) {
	for i := range posts {
		served.add(posts[i].ID)
		if posts[i].Type == db_enums.PostTypeRepost && posts[i].ParentID != nil {
			served.add(*posts[i].ParentID)
		}
	}
}

// BuildFeedTab é o feed inicial filtrado pela aba; só a "Para você" completa com desconhecidos.
func BuildFeedTab(userId uint64, tab string, limit int, served *FeedScroll, data *gorm.DB) (*[]Post, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}

	var posts []Post
	var err error
	if limit < 1 || limit > 50 {
		limit = 10
	}
	if served == nil {
		served = &FeedScroll{} // sem rolagem, ainda é preciso lembrar o que este pedido descartou
	}
	staff, err := IsStaffProfile(userId, db)
	if err != nil {
		return nil, err
	}
	// Posts de comunidades só entram no feed após validar, canal por canal,
	// acesso à comunidade e permissão de visualização.
	var followed []uint64
	if err = db.Model(&ProfileFollow{}).Where("follower_id = ? AND status = ?", userId, "accepted").Pluck("following_id", &followed).Error; err != nil {
		return nil, err
	}
	var communities []Community
	if err := db.Find(&communities).Error; err != nil {
		return nil, err
	}
	visibleChannelIDs := make([]uint64, 0)
	for i := range communities {
		community := &communities[i]
		member, err := GetCommunityMemberByProfile(community, &Profile{HiddenTableID: HiddenTableID{ID: userId}}, db)
		if err != nil {
			return nil, err
		}
		canAccess, err := CanProfileAccessCommunityMetadata(community, &Profile{HiddenTableID: HiddenTableID{ID: userId}}, db)
		if err != nil {
			return nil, err
		}
		if !canAccess || (community.Visibility == db_enums.CommunityVisibilityTypePrivate && (member == nil || member.Status != db_enums.CommunityMemberStatusTypeActive)) {
			continue
		}
		channels, err := ListCommunityChannels(community, member, db)
		if err != nil {
			continue
		}
		for _, channel := range channels {
			if channel.Type == db_enums.CommunityChannelTypeForum && ProfileHasPermissionCommunity(channel.Permissions, db_enums.CommunityPermViewChannels) {
				visibleChannelIDs = append(visibleChannelIDs, channel.ID)
			}
		}
	}
	primaryCond := "((posts.community_channel_id IS NULL AND posts.community_id IS NULL AND (posts.profile_id IN ? OR " + followedReplyCond + ")) OR posts.community_channel_id IN ?) AND " + notCommentCond
	primaryArgs := func() []any { return []any{followed, userId, visibleChannelIDs} }
	switch tab {
	case FeedFollowing, FeedFriends:
		primaryCond = "posts.community_channel_id IS NULL AND posts.community_id IS NULL AND posts.profile_id IN ? AND " + notCommentCond
		if tab == FeedFriends {
			var friends []uint64
			// Amigos: seguimento aceito nos dois sentidos (DOUGLAS.md, seção 2.3).
			if err := db.Model(&ProfileFollow{}).Where("follower_id = ? AND status = ? AND following_id IN (SELECT follower_id FROM profile_follows WHERE following_id = ? AND status = 'accepted')", userId, "accepted", userId).Pluck("following_id", &friends).Error; err != nil {
				return nil, err
			}
			followed = friends
		}
		primaryArgs = func() []any { return []any{followed} }
	case FeedProfile:
		primaryCond = "posts.community_channel_id IS NULL AND posts.community_id IS NULL AND (posts.profile_id IN ? OR " + followedReplyCond + ") AND " + notCommentCond
		primaryArgs = func() []any { return []any{followed, userId} }
	case FeedCommunities:
		primaryCond = "posts.community_channel_id IN ? AND " + notCommentCond
		primaryArgs = func() []any { return []any{visibleChannelIDs} }
	}
	// O pool só leva o que a pontuação usa; os preloads completos vêm só para as postagens escolhidas.
	preload := feedPreloadLight
	viewer := &Profile{HiddenTableID: HiddenTableID{ID: userId}}
	if len(followed) == 0 {
		followed = []uint64{0}
	}
	if len(visibleChannelIDs) == 0 {
		visibleChannelIDs = []uint64{0}
	}

	// fetch devolve o pool do Douglas: as postagens da camada pedida, as mais recentes primeiro.
	fetch := func(seen bool, size int) ([]Post, error) {
		// As postagens de quem está buscando nunca entram no próprio feed.
		base := func() *gorm.DB {
			q := db.Model(&Post{}).Where("posts.deleted = ? AND posts.profile_id <> ?", false, userId)
			q = excludeFeedInvisible(excludeFeedMuted(served.exclude(q), userId), userId, staff)
			return q.Where(feedHistoryCond(seen), userId, userId)
		}
		var pool []Post
		if err := preload(base().Where(primaryCond, primaryArgs()...).
			Order("posts.created_at DESC").Order("posts.id DESC").Limit(size)).Find(&pool).Error; err != nil {
			return nil, err
		}
		// Só a "Para você" e a "Perfil" descobrem: completam com perfis que o usuário não segue.
		if (tab == "" || tab == FeedProfile) && len(pool) < size {
			var extra []Post
			if err := preload(base().
				Where("posts.community_id IS NULL AND posts.community_channel_id IS NULL AND posts.parent_id IS NULL").
				Where("posts.profile_id NOT IN ?", followed).
				Where(notAppProfilePostCond).
				Where("NOT "+followedReplyCond, userId).
				Order("posts.created_at DESC").Order("posts.id DESC").Limit(size - len(pool))).Find(&extra).Error; err != nil {
				return nil, err
			}
			pool = append(pool, extra...)
		}
		return pool, nil
	}

	posts, err = douglasFeed(viewer, douglasParamsFor(tab), tab == "" || tab == FeedProfile, limit, served, fetch, db)
	if err != nil {
		return nil, err
	}
	if err = served.save(db); err != nil {
		return nil, err
	}
	return &posts, MarkSeenPosts(posts, userId, db)
}

// feedHistoryCond separa as camadas do feed: já vistas pelo perfil (?) ou não. Repost e citação contam
// como vistos quando o original foi. Cada teste é uma busca pela chave (profile_id, post_id), sem OR
// dentro do EXISTS.
func feedHistoryCond(seen bool) string {
	const (
		own    = "EXISTS (SELECT 1 FROM profile_post_histories h WHERE h.profile_id = ? AND h.post_id = posts.id)"
		parent = "(posts.type IN ('REPOST','QUOTE') AND posts.parent_id IS NOT NULL AND EXISTS (SELECT 1 FROM profile_post_histories h WHERE h.profile_id = ? AND h.post_id = posts.parent_id))"
	)
	if seen {
		return "(" + own + " OR " + parent + ")"
	}
	return "NOT (" + own + " OR " + parent + ")"
}

func BuildCommunityFeed(profile *Profile, community *Community, channelID uint64, limit int, served *FeedScroll, data *gorm.DB) (*[]Post, error) {
	return BuildCommunityFeedWithAccess(profile, community, channelID, nil, limit, served, data)
}

// communityVisibleChannelIDs devolve os canais fórum visíveis ao perfil (filtrados por canal e acesso da organização).
func communityVisibleChannelIDs(profile *Profile, community *Community, channelID uint64, access *AccessSet, db *gorm.DB) ([]uint64, error) {
	if db == nil || profile == nil || profile.ID == 0 || community == nil || community.ID == 0 {
		return nil, errors.New("Parâmetros de feed inválidos")
	}
	member, err := ViewerMember(community, profile, db)
	if err != nil {
		return nil, err
	}
	canAccess, err := CanProfileAccessCommunityMetadata(community, profile, db)
	if err != nil {
		return nil, err
	}
	staff, err := IsStaffProfile(profile.ID, db)
	if err != nil {
		return nil, err
	}
	if !canAccess || (!staff && community.Visibility == db_enums.CommunityVisibilityTypePrivate && (member == nil || member.Status != db_enums.CommunityMemberStatusTypeActive)) {
		return nil, gorm.ErrRecordNotFound
	}
	channels, err := ListCommunityChannels(community, member, db)
	if err != nil {
		return nil, err
	}
	var ids []uint64
	for _, ch := range channels {
		if ch.Type != db_enums.CommunityChannelTypeForum || !ProfileHasPermissionCommunity(ch.Permissions, db_enums.CommunityPermViewChannels) {
			continue
		}
		if !access.Can(ch.ID) {
			continue
		}
		if channelID == 0 || channelID == ch.ID {
			ids = append(ids, ch.ID)
		}
	}
	if channelID != 0 && len(ids) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return ids, nil
}

// BuildCommunityEventsWithAccess lista os eventos ativos (futuros ou iniciados há menos de 90 dias) da comunidade, em ordem cronológica.
func BuildCommunityEventsWithAccess(profile *Profile, community *Community, access *AccessSet, limit, offset int, data *gorm.DB) (*[]Post, error) {
	db := getReadDB(data)
	if db == nil || profile == nil || profile.ID == 0 || community == nil || community.ID == 0 {
		return nil, errors.New("Parâmetros de eventos inválidos")
	}
	ids, err := communityVisibleChannelIDs(profile, community, 0, access, db)
	if err != nil {
		return nil, err
	}
	if limit < 1 || limit > 50 {
		limit = 10
	}
	posts := make([]Post, 0)
	err = db.Model(&Post{}).
		Joins("JOIN post_fragments ev ON ev.post_id = posts.id AND ev.type = ? AND ev.starts_at > ?", db_enums.PostFragmentEvent, time.Now().UTC().AddDate(0, 0, -90)).
		Where("posts.deleted = ? AND posts.community_id = ? AND (posts.community_channel_id IS NULL OR posts.community_channel_id IN ?)", false, community.ID, ids).
		Order("ev.starts_at ASC").Order("posts.id ASC").Offset(offset).Limit(limit).
		Preload("Fragments").Preload("Profile").Find(&posts).Error
	if err != nil {
		return nil, err
	}
	posts = FilterVisiblePosts(posts, profile, db)
	return &posts, nil
}

// BuildCommunityFeedWithAccess é o feed da comunidade (ou de um canal) já limitado aos canais que a lista
// de acesso da organização libera. access nil = sem restrição de organização.
func BuildCommunityFeedWithAccess(profile *Profile, community *Community, channelID uint64, access *AccessSet, limit int, served *FeedScroll, data *gorm.DB) (*[]Post, error) {
	db := getReadDB(data)
	if db == nil || profile == nil || profile.ID == 0 || community == nil || community.ID == 0 {
		return nil, errors.New("Parâmetros de feed inválidos")
	}
	ids, err := communityVisibleChannelIDs(profile, community, channelID, access, db)
	if err != nil {
		return nil, err
	}
	if limit < 1 || limit > 50 {
		limit = 10
	}
	posts := make([]Post, 0)
	if len(ids) == 0 {
		return &posts, nil
	}
	if served == nil {
		served = &FeedScroll{}
	}
	staff, err := IsStaffProfile(profile.ID, db)
	if err != nil {
		return nil, err
	}
	fetch := func(seen bool, size int) ([]Post, error) {
		var pool []Post
		q := db.Model(&Post{}).Where("posts.deleted = ? AND posts.community_id = ? AND posts.community_channel_id IN ?", false, community.ID, ids)
		q = excludeFeedInvisible(served.exclude(q), profile.ID, staff)
		err := feedPreloadLight(q.Where(feedHistoryCond(seen), profile.ID, profile.ID).Where(notCommentCond).
			Order("posts.created_at DESC").Order("posts.id DESC").Limit(size)).Find(&pool).Error
		return pool, err
	}
	posts, err = douglasFeed(profile, douglasScoped, false, limit, served, fetch, db)
	if err != nil {
		return nil, err
	}
	if err = served.save(db); err != nil {
		return nil, err
	}
	return &posts, MarkSeenPosts(posts, profile.ID, db)
}
