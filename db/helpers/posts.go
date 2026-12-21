package db_helpers

import (
	"errors"
	"net/http"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/errorz"
)

func CreatePost(fragments []_db.PostFragment, profile *_db.Profile, orgUser *_db.User, community *_db.Community, channel *_db.CommunityChannel, title *string, postType db_enums.PostType, parentID *uint64, data *gorm.DB) (*_db.Post, error) {
	db := getWriteDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var textParts []string
	for _, fragment := range fragments {
		if fragment.Content != "" {
			textParts = append(textParts, fragment.Content)
		}
	}
	postTitle := ""
	if title != nil {
		postTitle = *title
	}
	post := &_db.Post{
		ProfileID:   profile.ID,
		OrgUserID:   nil,
		CommunityID: nil,
		ParentID:    parentID,
		Type:        postType,
		Title:       postTitle,
		Fragments:   fragments,
	}
	{
		org, err := GetOrganizationByProfile(*profile, db)
		if org != nil && err == nil {
			if !UserHaveOrganizationPerm(orgUser, org, db_enums.OrganizationRolePermPost, db) {
				return nil, errors.New("Profile not authorized to post on organization")
			}
			post.OrgUserID = &orgUser.ID
		}
	}
	if community != nil {
		// Toda postagem de comunidade fica num canal, e é o canal que dá a permissão
		// (channel vem de GetCommunityChannelByID, já com as permissões do perfil).
		// Exceção: evento pode existir só na comunidade, sem canal (o canal é só para anunciá-lo).
		if channel == nil && postType == db_enums.PostTypeEvent {
			if !ProfileHasCommunityPermission(profile, community, db_enums.CommunityPermManageEvents, db) {
				return nil, errors.New("Profile not authorized to create events")
			}
			post.CommunityID = &community.ID
			post.Community = community
			return insertPost(db, post, profile, nil)
		}
		if channel == nil || channel.CommunityID != community.ID || channel.Type != db_enums.CommunityChannelTypeForum {
			return nil, errors.New("Postagem de comunidade precisa de um canal")
		}
		permission := db_enums.CommunityPermPost
		if parentID != nil && postType != db_enums.PostTypeRepost && postType != db_enums.PostTypeQuote {
			permission = db_enums.CommunityPermComment
		}
		if postType == db_enums.PostTypeEvent {
			permission = db_enums.CommunityPermManageEvents
		}
		if !ProfileHasPermissionCommunity(channel.Permissions, permission) {
			return nil, errors.New("Profile not authorized to post on channel")
		}
		post.CommunityID = &community.ID
		post.CommunityChannelID = &channel.ID
		post.Community = community
	}
	return insertPost(db, post, profile, channel)
}

func insertPost(db *gorm.DB, post *_db.Post, profile *_db.Profile, channel *_db.CommunityChannel) (*_db.Post, error) {
	res := db.Preload("Community").Preload("CommunityChannel").Preload("Parent").Preload("Fragments").Preload("Fragments.Options").Create(post)
	if res.Error != nil {
		return nil, res.Error
	}
	post.Profile = *profile
	post.CommunityChannel = channel
	// Toda postagem e comentário nasce com o upvote do autor. Repost não é conteúdo próprio.
	if post.Type != db_enums.PostTypeRepost {
		if _, err := CreatePostLike(profile, post, db_enums.PostLikeTypeLike, db); err != nil {
			return nil, err
		}
		post.Score, post.MyVote = 1, db_enums.PostLikeTypeLike
	}
	return post, nil
}

// ProfileCanSeePost é a versão para listas: qualquer falha do banco conta como "não pode ver", e a
// postagem simplesmente sai da lista. Onde a falha precisa chegar ao cliente, use ProfileCanSeePostErr.
func ProfileCanSeePost(post *_db.Post, profile *_db.Profile, db *gorm.DB) bool {
	ok, err := ProfileCanSeePostErr(post, profile, db)
	return err == nil && ok
}

// ProfileCanSeePostErr devolve a falha do banco em vez de liberar ou negar em silêncio: uma consulta
// que falha nunca vira "pode ver".
func ProfileCanSeePostErr(post *_db.Post, profile *_db.Profile, db *gorm.DB) (bool, error) {
	ok, err := profileCanSeePost(post, profile, db)
	if err != nil || ok {
		return ok, err
	}
	if profile == nil {
		return false, nil
	}
	return IsStaffProfile(profile.ID, db)
}

func profileCanSeePost(post *_db.Post, profile *_db.Profile, db *gorm.DB) (bool, error) {
	if post == nil || post.ID == 0 {
		return false, nil
	}
	// App só vê postagem das comunidades onde está instalado e as próprias.
	if profile != nil && profile.ID != post.ProfileID {
		isApp, err := IsAppProfile(profile.ID, db)
		if err != nil {
			return false, err
		}
		if isApp {
			if post.CommunityID == nil {
				return false, nil
			}
			installed, err := AppInstalledIn(profile.ID, *post.CommunityID, db)
			if err != nil || !installed {
				return false, err
			}
		}
	}
	// Bloqueio vale nos dois sentidos, inclusive dentro de comunidades.
	if profile != nil && profile.ID != post.ProfileID {
		blocked, err := IsBlockedBetween(profile.ID, post.ProfileID, db)
		if err != nil || blocked {
			return false, err
		}
	}
	// Autor é uma organização suspensa, ou a comunidade está suspensa.
	suspended, err := OrganizationSuspendedByProfile(post.ProfileID, db)
	if err != nil || suspended {
		return false, err
	}
	if post.CommunityID != nil {
		return canSeeCommunityPost(post, profile, db)
	}
	var viewerID uint64
	if profile != nil {
		viewerID = profile.ID
	}
	if viewerID != 0 && viewerID == post.ProfileID {
		return true, nil
	}
	author := &post.Profile
	if author.ID == 0 {
		loaded, err := GetProfileByID(post.ProfileID, db)
		if err != nil || loaded == nil {
			return false, err
		}
		author = loaded
	}
	// Perfil privado: só seguidores aceitos; público: qualquer um.
	return CanSeeProfileContent(author, viewerID, db)
}

// canSeeCommunityPost: exige acesso à comunidade (privada: só membros ativos; suspensa: ninguém) e
// permissão de ver o canal. Vale também para o autor que saiu ou foi banido.
func canSeeCommunityPost(post *_db.Post, profile *_db.Profile, db *gorm.DB) (bool, error) {
	community, err := GetCommunityByID(*post.CommunityID, db)
	if err != nil || community == nil {
		return false, err
	}
	ok, err := CanProfileAccessCommunityMetadata(community, profile, db)
	if err != nil || !ok || post.CommunityChannelID == nil {
		return ok, err
	}
	var member *_db.CommunityMember
	if profile != nil && profile.ID != 0 {
		if member, err = GetCommunityMemberByProfile(community, profile, db); err != nil {
			return false, err
		}
	}
	channel, err := GetCommunityChannelByID(*post.CommunityChannelID, community, member, db)
	// Sem acesso ao canal (ou cargo de convidado ausente) é falta de permissão, não falha do banco.
	if errors.Is(err, ErrCommunityNoAccess) || errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	return channel != nil, err
}

// applyCounts preenche o número de comentários visíveis ao perfil e o de reposts.
func applyCounts(post *_db.Post, profile *_db.Profile, db *gorm.DB) error {
	var reposts int64
	err := db.Model(&_db.Post{}).Where("parent_id = ? AND deleted = false AND type = ?", post.ID, db_enums.PostTypeRepost).
		Count(&reposts).Error
	if err != nil {
		return err
	}

	// A visibilidade só depende do autor, da comunidade e do canal: basta conferir
	// um comentário de cada grupo, em vez de um por um.
	var groups []struct {
		ID                 uint64
		ProfileID          uint64
		CommunityID        *uint64
		CommunityChannelID *uint64
		Total              int64
	}
	err = db.Model(&_db.Post{}).
		Select("MIN(id) AS id, profile_id, community_id, community_channel_id, COUNT(*) AS total").
		Where("parent_id = ? AND deleted = false AND type = ?", post.ID, db_enums.PostTypePost).
		Group("profile_id, community_id, community_channel_id").
		Scan(&groups).Error
	if err != nil {
		return err
	}
	var comments int64
	for _, g := range groups {
		sample := &_db.Post{
			TableID:            _db.TableID{ID: g.ID},
			ProfileID:          g.ProfileID,
			CommunityID:        g.CommunityID,
			CommunityChannelID: g.CommunityChannelID,
		}
		if ProfileCanSeePost(sample, profile, db) {
			comments += g.Total
		}
	}
	post.CommentCount, post.RepostCount = &comments, &reposts
	return nil
}

// AttachOriginal preenche o "parent" de um repost/quote só se quem vê pode ver o original;
// caso contrário ele fica vazio (a postagem em si continua visível).
func AttachOriginal(post *_db.Post, profile *_db.Profile, db *gorm.DB) {
	post.Original = nil
	if t := post.Type; (t != db_enums.PostTypeRepost && t != db_enums.PostTypeQuote) || post.Parent == nil ||
		post.Parent.Deleted || !ProfileCanSeePost(post.Parent, profile, db) {
		return
	}
	var viewerID uint64
	if profile != nil {
		viewerID = profile.ID
	}
	orig := *post.Parent
	ApplyPollVisibility(&orig, viewerID, db)
	_ = applyMyVote(&orig, viewerID, db)
	_ = applyCounts(&orig, profile, db)
	post.Original = &orig
}

// FilterVisiblePosts remove as postagens que o perfil não pode ver e esconde resultados de enquetes.
func FilterVisiblePosts(posts []_db.Post, profile *_db.Profile, db *gorm.DB) []_db.Post {
	out := make([]_db.Post, 0, len(posts))
	var viewerID uint64
	if profile != nil {
		viewerID = profile.ID
	}
	for i := range posts {
		if !ProfileCanSeePost(&posts[i], profile, db) {
			continue
		}
		ApplyPollVisibility(&posts[i], viewerID, db)
		// Numa lista, uma falha aqui só deixa a seta sem marcar.
		_ = applyMyVote(&posts[i], viewerID, db)
		// Aqui uma falha só deixa a postagem sem os contadores.
		_ = applyCounts(&posts[i], profile, db)
		AttachOriginal(&posts[i], profile, db)
		// Repost não tem conteúdo próprio: sem original visível, não há o que mostrar.
		if posts[i].Type == db_enums.PostTypeRepost && posts[i].Original == nil {
			continue
		}
		AttachThread(&posts[i], profile, db)
		out = append(out, posts[i])
	}
	return out
}
func GetPostByIDAndProfile(postID uint64, profile *_db.Profile, db *gorm.DB) (*_db.Post, error) {
	var post *_db.Post
	res := db.Preload("Profile").Preload("Community").Preload("CommunityChannel").Preload("Parent").Preload("Parent.Profile").Preload("Parent.Community").Preload("Parent.CommunityChannel").
		Preload("Parent.Fragments").Preload("Parent.Fragments.Options").Preload("Fragments").Preload("Fragments.Options").Where("id = ? AND deleted = false", postID).First(&post)
	if res.Error != nil {
		return nil, res.Error
	}
	if profile != nil && profile.ID != post.ProfileID {
		staff, err := IsStaffProfile(profile.ID, db)
		if err != nil {
			return nil, err
		}
		if !staff { // falha na consulta de bloqueio não libera a postagem
			blocked, err := HasBlocked(post.ProfileID, profile.ID, db)
			if err != nil {
				return nil, err
			}
			if blocked {
				return nil, ErrBlockedByAuthor
			}
		}
	}
	visible, err := ProfileCanSeePostErr(post, profile, db)
	if err != nil {
		return nil, err
	}
	if !visible {
		return nil, errors.New("Perfil não autorizado a ver este post")
	}
	// Visitante (viewerID 0) também não vê a contagem de enquete aberta.
	var viewerID uint64
	if profile != nil {
		viewerID = profile.ID
	}
	ApplyPollVisibility(post, viewerID, db)
	if err := applyMyVote(post, viewerID, db); err != nil {
		return nil, err
	}
	if err := applyCounts(post, profile, db); err != nil {
		return nil, err
	}
	AttachOriginal(post, profile, db)
	return post, nil
}

// GetRemovedPostForReview devolve uma postagem removida pela moderação (COMMUNITY ou PLATFORM) a quem pode revê-la:
// o autor, a equipe da plataforma e, nas removidas pela comunidade, quem tem a permissão de apagar postagens nela.
// Marca Removed=true. Devolve (nil, nil) se não existe, não foi removida pela moderação ou quem pede não pode ver.
// Apagadas pelo próprio autor (removed_by vazio) continuam inacessíveis.
func GetRemovedPostForReview(postID uint64, profile *_db.Profile, db *gorm.DB) (*_db.Post, error) {
	if profile == nil {
		return nil, nil
	}
	var post _db.Post
	err := db.Preload("Profile").Preload("Community").Preload("CommunityChannel").Preload("Fragments").Preload("Fragments.Options").
		Where("id = ? AND deleted = true AND removed_by <> ''", postID).Limit(1).Find(&post).Error
	if err != nil || post.ID == 0 {
		return nil, err
	}
	allowed := profile.ID == post.ProfileID
	if !allowed {
		if staff, err := IsStaffProfile(profile.ID, db); err != nil {
			return nil, err
		} else if staff {
			allowed = true
		}
	}
	if !allowed && post.RemovedBy == db_enums.PostRemovedByCommunity && post.Community != nil {
		allowed = ProfileHasCommunityPermission(profile, post.Community, db_enums.CommunityPermPostDelete, db)
	}
	if !allowed {
		return nil, nil
	}
	post.Removed = true
	return &post, nil
}

func GetPostFragmentByIdAndProfile(postId uint64, fragmentId uint64, profile _db.Profile, db *gorm.DB) (*_db.PostFragment, error) {
	var fragment *_db.PostFragment
	res := db.Preload("Options").Preload("Post").Where("id = ? AND post_id = ?", fragmentId, postId).First(&fragment)
	if res.Error != nil {
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, res.Error
	}
	// Como em GetPostByIDAndProfile, é erro: assim uma falha do banco na checagem não vira "não existe".
	visible, err := ProfileCanSeePostErr(&fragment.Post, &profile, db)
	if err != nil {
		return nil, err
	}
	if !visible {
		return nil, errors.New("Perfil não autorizado a ver este post")
	}
	return fragment, nil
}

// ErrBlockedByAuthor: o autor do post bloqueou quem está pedindo.
var ErrBlockedByAuthor = errors.New("Perfil bloqueado pelo autor do post")

// BlockedByAuthorErr devolve o erro 403 de quem foi bloqueado pelo autor, ou nil para qualquer outro erro.
func BlockedByAuthorErr(err error) error {
	if errors.Is(err, ErrBlockedByAuthor) {
		return &errorz.TypedTxErr{Status: http.StatusForbidden, Code: api_errors.BlockedByAuthor}
	}
	return nil
}
