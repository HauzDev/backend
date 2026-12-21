package db_helpers

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

const voteScoreSQL = "((SELECT COUNT(*) FROM post_likes l WHERE l.post_id = posts.id AND l.type = 'UPVOTE') - (SELECT COUNT(*) FROM post_likes l WHERE l.post_id = posts.id AND l.type = 'DOWNVOTE'))"

// viewsSQL conta quem já viu a postagem.
const viewsSQL = "(SELECT COUNT(*) FROM profile_post_histories h WHERE h.post_id = posts.id)"

var profilePostOrders = map[string]string{
	// popular: votos pesam mais que visualizações.
	"popular":  "(" + voteScoreSQL + " * 3 + " + viewsSQL + ") DESC, posts.created_at DESC, posts.id DESC",
	"views":    viewsSQL + " DESC, posts.created_at DESC, posts.id DESC",
	"new":      "posts.created_at DESC, posts.id DESC",
	"top":      voteScoreSQL + " DESC, posts.created_at DESC, posts.id DESC",
	"worst":    voteScoreSQL + " ASC, posts.created_at DESC, posts.id DESC",
	"comments": "(SELECT COUNT(*) FROM posts c WHERE c.parent_id = posts.id AND c.deleted = false) DESC, posts.created_at DESC, posts.id DESC",
}

// ValidProfilePostSort informa se a ordenação existe (new, popular, views, top, worst, comments).
func ValidProfilePostSort(key string) bool {
	_, ok := profilePostOrders[key]
	return ok
}

// ProfilePostScope limita a consulta às postagens do próprio perfil ("profile"), às feitas em comunidades
// ("community") ou a todas (qualquer outro valor).
func ProfilePostScope(q *gorm.DB, scope string) *gorm.DB {
	switch scope {
	case "profile":
		return q.Where("posts.community_id IS NULL")
	case "community":
		return q.Where("posts.community_id IS NOT NULL")
	}
	return q
}

// ListProfilePostsChunk lê um bloco de postagens do perfil (kind: all, post ou comment), sem filtro de visibilidade.
func ListProfilePostsChunk(profileID uint64, kind, scope, sortKey string, offset, limit int, tx *gorm.DB) ([]_db.Post, error) {
	q := getWriteDB(tx).Model(&_db.Post{}).Where("posts.profile_id = ? AND posts.deleted = ?", profileID, false)
	switch kind {
	case "post":
		q = q.Where("posts.parent_id IS NULL")
	case "comment":
		q = q.Where("posts.parent_id IS NOT NULL")
	}
	q = ProfilePostScope(q, scope)
	var chunk []_db.Post
	err := q.Order(profilePostOrders[sortKey]).Offset(offset).Limit(limit).
		Preload("Fragments").Preload("Fragments.Options").Preload("Profile").
		Preload("Parent").Preload("Parent.Profile").Preload("Parent.Community").Preload("Parent.CommunityChannel").
		Preload("Parent.Fragments").Preload("Parent.Fragments.Options").
		Find(&chunk).Error
	return chunk, err
}

// ResolveFollowRequest aceita (accept) ou recusa um pedido de seguir pendente; retorna as linhas afetadas.
func ResolveFollowRequest(followerID, followingID uint64, accept bool, tx *gorm.DB) (int64, error) {
	q := getWriteDB(tx).Model(&_db.ProfileFollow{}).Where("follower_id = ? AND following_id = ? AND status = ?", followerID, followingID, "pending")
	var res *gorm.DB
	if accept {
		res = q.Update("status", "accepted")
	} else {
		res = q.Delete(&_db.ProfileFollow{})
	}
	return res.RowsAffected, res.Error
}

// AreMutualFollowers conta (0..2) os seguimentos aceitos entre os dois perfis.
func CountAcceptedFollowsBetween(a, b uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.ProfileFollow{}).
		Where("((follower_id = ? AND following_id = ?) OR (follower_id = ? AND following_id = ?)) AND status = ?", a, b, b, a, "accepted").
		Count(&n).Error
	return n, err
}

// SetBestFriend marca o seguido como melhor amigo; retorna as linhas afetadas.
func SetBestFriend(followerID, followingID uint64, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Model(&_db.ProfileFollow{}).Where("follower_id = ? AND following_id = ? AND status = ? AND is_best_friend IS NOT TRUE", followerID, followingID, "accepted").Update("is_best_friend", true)
	return res.RowsAffected, res.Error
}

// UnsetBestFriend tira a marca de melhor amigo.
func UnsetBestFriend(followerID, followingID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.ProfileFollow{}).Where("follower_id = ? AND following_id = ?", followerID, followingID).Update("is_best_friend", false).Error
}

// CreateAcknowledgment grava o reconhecimento.
func CreateAcknowledgment(ack *_db.Acknowledgment, tx *gorm.DB) error {
	return getWriteDB(tx).Create(ack).Error
}

// GetApprovedAcknowledgment devolve o reconhecimento aprovado do perfil; ID == 0 se não existir.
func GetApprovedAcknowledgment(ackID, receiverID uint64, tx *gorm.DB) (*_db.Acknowledgment, error) {
	var ack _db.Acknowledgment
	err := getWriteDB(tx).Where("id = ? AND receiver_id = ? AND is_approved = true", ackID, receiverID).Limit(1).Find(&ack).Error
	return &ack, err
}

// CreateAcknowledgmentComment grava o comentário do reconhecimento.
func CreateAcknowledgmentComment(comment *_db.AcknowledgmentComment, tx *gorm.DB) error {
	return getWriteDB(tx).Create(comment).Error
}

// ListApprovedAcknowledgments lista os reconhecimentos aprovados do perfil, com remetente e comentários.
func ListApprovedAcknowledgments(receiverID uint64, page, limit int, tx *gorm.DB) ([]_db.Acknowledgment, error) {
	var list []_db.Acknowledgment
	err := getWriteDB(tx).Where("receiver_id = ? AND is_approved = true", receiverID).
		Preload("Sender").
		Preload("Comments", func(q *gorm.DB) *gorm.DB { return q.Order("created_at ASC") }).
		Preload("Comments.Author").
		Order("created_at DESC").Offset(page * limit).Limit(limit).Find(&list).Error
	return list, err
}

// DeleteFollow remove o seguimento de follower para following.
func DeleteFollow(followerID, followingID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Where("follower_id = ? AND following_id = ?", followerID, followingID).Delete(&_db.ProfileFollow{}).Error
}

// DeleteFollowBetween remove o seguimento nos dois sentidos.
func DeleteFollowBetween(a, b uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Where("(follower_id = ? AND following_id = ?) OR (follower_id = ? AND following_id = ?)", a, b, b, a).Delete(&_db.ProfileFollow{}).Error
}

// DeleteFollowRequestNotification apaga a notificação de pedido de seguir.
func DeleteFollowRequestNotification(profileID, actorID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Where("profile_id = ? AND actor_id = ? AND type = ?", profileID, actorID, db_enums.NotificationFollowRequest).Delete(&_db.Notification{}).Error
}

// UpsertFollow grava o seguimento, atualizando o status se já existir.
func UpsertFollow(followerID, followingID uint64, status string, tx *gorm.DB) error {
	follow := _db.ProfileFollow{FollowerID: followerID, FollowingID: followingID, Status: status}
	return getWriteDB(tx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "follower_id"}, {Name: "following_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{"status": status}),
	}).Create(&follow).Error
}

// DeleteProfileBlock desfaz o bloqueio.
func DeleteProfileBlock(blockerID, blockedID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Where("blocker_id = ? AND blocked_id = ?", blockerID, blockedID).Delete(&_db.ProfileBlock{}).Error
}

// CreateProfileBlock bloqueia (idempotente).
func CreateProfileBlock(blockerID, blockedID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Omit("Blocker", "Blocked").Clauses(clause.OnConflict{DoNothing: true}).
		Create(&_db.ProfileBlock{BlockerID: blockerID, BlockedID: blockedID, CreatedAt: time.Now()}).Error
}

// ---- organizações ----

// ListPendingOrganizationInvites lista convites pendentes de organizações não suspensas.
func ListPendingOrganizationInvites(userID uint64, page, limit int, tx *gorm.DB) ([]_db.OrganizationMember, error) {
	var out []_db.OrganizationMember
	err := getWriteDB(tx).Where("user_id = ? AND status = ?", userID, "pending").
		Where("organization_id NOT IN (SELECT id FROM organizations WHERE suspended_at IS NOT NULL AND (suspended_until IS NULL OR suspended_until > now()))").
		Order("created_at DESC, organization_id DESC").Offset(page * limit).Limit(limit).Find(&out).Error
	return out, err
}

// ListAcceptedOrganizationMemberships lista as organizações das quais o usuário é membro.
func ListAcceptedOrganizationMemberships(userID uint64, tx *gorm.DB) ([]_db.OrganizationMember, error) {
	var out []_db.OrganizationMember
	err := getWriteDB(tx).Preload("Organization.Profile").Where("user_id = ? AND status = ?", userID, "accepted").Find(&out).Error
	return out, err
}

// ReplaceMemberCommunitiesAccess troca a lista de comunidades do membro e o flag de restrição.
func ReplaceMemberCommunitiesAccess(orgID, userID uint64, rows []_db.OrganizationMemberCommunity, restricted bool, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if err := db.Where("organization_id = ? AND user_id = ?", orgID, userID).Delete(&_db.OrganizationMemberCommunity{}).Error; err != nil {
		return err
	}
	if len(rows) > 0 {
		if err := db.Omit("Member", "Community").Create(&rows).Error; err != nil {
			return err
		}
	}
	return db.Model(&_db.OrganizationMember{}).Where("organization_id = ? AND user_id = ?", orgID, userID).Update("communities_restricted", restricted).Error
}

// ListMemberCommunityNames lista os nomes das comunidades liberadas ao membro.
func ListMemberCommunityNames(orgID, userID uint64, tx *gorm.DB) ([]string, error) {
	names := []string{}
	err := getWriteDB(tx).Table("communities").
		Joins("JOIN organization_member_communities m ON m.community_id = communities.id").
		Where("m.organization_id = ? AND m.user_id = ?", orgID, userID).
		Order("lc_name").Pluck("communities.name", &names).Error
	return names, err
}

// ListCommunityNamesByIDs lista os nomes das comunidades.
func ListCommunityNamesByIDs(ids []uint64, tx *gorm.DB) ([]string, error) {
	var names []string
	err := getWriteDB(tx).Table("communities").Where("id IN ?", ids).Order("lc_name").Pluck("name", &names).Error
	return names, err
}

// CommunityChannelExists informa se o canal existe.
func CommunityChannelExists(id uint64, tx *gorm.DB) (bool, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.CommunityChannel{}).Where("id = ?", id).Count(&n).Error
	return n > 0, err
}

// ReloadOrganization recarrega a organização com perfil e cargos.
func ReloadOrganization(org *_db.Organization, tx *gorm.DB) error {
	return getWriteDB(tx).Preload("Profile").Preload("Roles").First(org, "id = ?", org.ID).Error
}

// ListUserOrganizationRequests lista os pedidos de organização do usuário.
func ListUserOrganizationRequests(userID uint64, page, limit int, tx *gorm.DB) ([]_db.OrganizationRequest, error) {
	var out []_db.OrganizationRequest
	err := getWriteDB(tx).Where("user_id = ?", userID).Order("created_at DESC, id DESC").Offset(page * limit).Limit(limit).Find(&out).Error
	return out, err
}

// ListOrganizationAuditLogs lista a auditoria da organização.
func ListOrganizationAuditLogs(orgID uint64, page, limit int, tx *gorm.DB) ([]_db.OrganizationAuditLog, error) {
	var out []_db.OrganizationAuditLog
	err := getWriteDB(tx).Preload("Author.Profile").Where("organization_id = ?", orgID).Order("created_at DESC, id DESC").Offset(page * limit).Limit(limit).Find(&out).Error
	return out, err
}

// ListAcceptedOrganizationMembers lista os membros aceitos, com usuário e cargos.
func ListAcceptedOrganizationMembers(orgID uint64, page, limit int, tx *gorm.DB) ([]_db.OrganizationMember, error) {
	var out []_db.OrganizationMember
	err := getWriteDB(tx).Preload("User.Profile").Preload("Roles.OrganizationRole").
		Where("organization_id = ? AND status = ?", orgID, "accepted").
		Order("created_at ASC, user_id ASC").Offset(page * limit).Limit(limit).Find(&out).Error
	return out, err
}

// CountAcceptedOrganizationMember conta (0 ou 1) o membro aceito.
func CountAcceptedOrganizationMember(orgID, userID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.OrganizationMember{}).Where("organization_id = ? AND user_id = ? AND status = ?", orgID, userID, "accepted").Count(&n).Error
	return n, err
}

// CountOrganizationMember conta (0 ou 1) o membro em qualquer status.
func CountOrganizationMember(orgID, userID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.OrganizationMember{}).Where("organization_id = ? AND user_id = ?", orgID, userID).Count(&n).Error
	return n, err
}

// GetAssignableOrganizationRole devolve o cargo atribuível (fora dono e membro-base); ID == 0 se não existir.
func GetAssignableOrganizationRole(roleID, orgID uint64, tx *gorm.DB) (*_db.OrganizationRole, error) {
	var role _db.OrganizationRole
	err := getWriteDB(tx).Where("id = ? AND organization_id = ? AND position NOT IN (0,255)", roleID, orgID).Limit(1).Find(&role).Error
	return &role, err
}

// GetOrganizationRoleRow devolve o cargo da organização; ID == 0 se não existir.
func GetOrganizationRoleRow(roleID, orgID uint64, tx *gorm.DB) (*_db.OrganizationRole, error) {
	var role _db.OrganizationRole
	err := getWriteDB(tx).Where("id = ? AND organization_id = ?", roleID, orgID).Limit(1).Find(&role).Error
	return &role, err
}

// GetOrganizationRoleByPosition devolve o cargo pela posição.
func GetOrganizationRoleByPosition(orgID uint64, position uint8, tx *gorm.DB) (*_db.OrganizationRole, error) {
	var role _db.OrganizationRole
	err := getWriteDB(tx).Where("organization_id = ? AND position = ?", orgID, position).First(&role).Error
	return &role, err
}

// CountMemberRoleAssignment conta (0 ou 1) a atribuição do cargo ao membro.
func CountMemberRoleAssignment(orgID, memberID, roleID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.OrganizationMemberRole{}).Where("organization_id = ? AND member_id = ? AND organization_role_id = ?", orgID, memberID, roleID).Count(&n).Error
	return n, err
}

// AssignOrganizationRole atribui o cargo ao membro.
func AssignOrganizationRole(orgID, memberID, roleID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Create(&_db.OrganizationMemberRole{OrganizationID: orgID, MemberID: memberID, OrganizationRoleID: roleID}).Error
}

// UnassignOrganizationRole tira o cargo do membro; retorna as linhas afetadas.
func UnassignOrganizationRole(orgID, memberID, roleID uint64, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Where("organization_id = ? AND member_id = ? AND organization_role_id = ?", orgID, memberID, roleID).Delete(&_db.OrganizationMemberRole{})
	return res.RowsAffected, res.Error
}

// UpdateOrganizationRole aplica as alterações e recarrega o cargo.
func UpdateOrganizationRole(role *_db.OrganizationRole, updates map[string]interface{}, tx *gorm.DB) (updateErr error, err error) {
	db := getWriteDB(tx)
	if e := db.Model(role).Updates(updates).Error; e != nil {
		return e, nil
	}
	return nil, db.First(role, "id = ?", role.ID).Error
}

// CreateOrganizationRole cria o cargo.
func CreateOrganizationRole(role *_db.OrganizationRole, tx *gorm.DB) error {
	return getWriteDB(tx).Create(role).Error
}

// CountCommunitiesOwnedBy conta as comunidades do perfil.
func CountCommunitiesOwnedBy(profileID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.Community{}).Where("owner_id = ?", profileID).Count(&n).Error
	return n, err
}

// DeleteOrganization apaga a organização.
func DeleteOrganization(org *_db.Organization, tx *gorm.DB) error {
	return getWriteDB(tx).Delete(org).Error
}

// IsOrganizationOwner informa se o usuário tem o cargo de dono (posição 0) na organização.
func IsOrganizationOwner(orgID, userID uint64, tx *gorm.DB) (bool, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.OrganizationRole{}).
		Joins("JOIN organization_member_roles omr ON omr.organization_role_id = organization_roles.id").
		Where("organization_roles.organization_id = ? AND organization_roles.position = 0 AND omr.member_id = ? AND omr.organization_id = ?", orgID, userID, orgID).
		Count(&n).Error
	return n > 0, err
}

// IsOrganizationOwnerRole informa se o membro tem o cargo de dono (posição OrganizationRoleOwner).
func IsOrganizationOwnerRole(orgID, userID uint64, tx *gorm.DB) (bool, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.OrganizationMemberRole{}).
		Joins("JOIN organization_roles r ON r.id = organization_member_roles.organization_role_id").
		Where("organization_member_roles.organization_id = ? AND organization_member_roles.member_id = ? AND r.position = ?", orgID, userID, db_enums.OrganizationRoleOwner).
		Count(&n).Error
	return n > 0, err
}

// DeleteOrganizationMember remove o membro/convite; retorna as linhas afetadas.
func DeleteOrganizationMember(orgID, userID uint64, tx *gorm.DB) (int64, error) {
	// Quem sai da organização perde a filiação (e não a recupera se voltar).
	if err := clearMemberAffiliation(orgID, userID, tx); err != nil {
		return 0, err
	}
	res := getWriteDB(tx).Where("organization_id = ? AND user_id = ?", orgID, userID).Delete(&_db.OrganizationMember{})
	return res.RowsAffected, res.Error
}

// AcceptOrganizationInvite aceita o convite pendente; retorna as linhas afetadas.
func AcceptOrganizationInvite(orgID, userID uint64, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Model(&_db.OrganizationMember{}).Where("organization_id = ? AND user_id = ? AND status = ?", orgID, userID, "pending").Update("status", "accepted")
	return res.RowsAffected, res.Error
}

// CreateOrganizationInvite cria o convite pendente.
func CreateOrganizationInvite(orgID, userID uint64, now time.Time, tx *gorm.DB) error {
	return getWriteDB(tx).Create(&_db.OrganizationMember{OrganizationID: orgID, UserID: userID, Status: "pending", CreatedAt: now}).Error
}

// UserExists informa se a conta existe.
func UserExists(id uint64, tx *gorm.DB) (bool, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.User{}).Where("id = ?", id).Count(&n).Error
	return n > 0, err
}

// ProfileUsernameTaken informa se o username (minúsculo) já está em uso.
func ProfileUsernameTaken(lcUsername string, tx *gorm.DB) (bool, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.Profile{}).Where("lc_username = ?", lcUsername).Count(&n).Error
	return n > 0, err
}

// CountPendingOrganizationRequestsByUsername conta pedidos pendentes para o username.
func CountPendingOrganizationRequestsByUsername(lcUsername string, tx *gorm.DB) (int64, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.OrganizationRequest{}).Where("status = ? AND lc_username = ?", db_enums.RequestStatusPending, lcUsername).Count(&n).Error
	return n, err
}

// CountPendingOrganizationRequestsByUser trava por usuário e conta os pedidos pendentes dele.
func CountPendingOrganizationRequestsByUser(userID uint64, tx *gorm.DB) (int64, error) {
	db := getWriteDB(tx)
	if err := db.Exec("SELECT pg_advisory_xact_lock(?)", int64(userID)).Error; err != nil {
		return 0, err
	}
	var n int64
	err := db.Model(&_db.OrganizationRequest{}).Where("status = ? AND user_id = ?", db_enums.RequestStatusPending, userID).Count(&n).Error
	return n, err
}

// CreateOrganizationRequest grava o pedido de organização.
func CreateOrganizationRequest(req *_db.OrganizationRequest, tx *gorm.DB) error {
	return getWriteDB(tx).Omit("User").Create(req).Error
}
