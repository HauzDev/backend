package db_helpers

import (
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// SetCommunityPosition grava a posição da comunidade na lista do perfil.
func SetCommunityPosition(communityID, profileID uint64, position int, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.CommunityMember{}).Where("community_id = ? AND profile_id = ?", communityID, profileID).Update("position", position).Error
}

// ListCommunityAuditLogs lista a auditoria da comunidade, com o autor carregado.
func ListCommunityAuditLogs(communityID uint64, page, limit int, tx *gorm.DB) ([]_db.CommunityAuditLog, error) {
	var logs []_db.CommunityAuditLog
	err := getWriteDB(tx).Where("community_id = ?", communityID).Preload("Author.Profile").Order("created_at DESC, id DESC").
		Limit(limit).Offset(page * limit).Find(&logs).Error
	return logs, err
}

// ListCommunityReportsByStatus lista as denúncias da comunidade por status.
func ListCommunityReportsByStatus(communityID uint64, status db_enums.ReportStatus, page, limit int, tx *gorm.DB) ([]_db.Report, error) {
	var reports []_db.Report
	err := getWriteDB(tx).Where("community_id = ? AND community_status = ?", communityID, status).
		Order("created_at ASC, id ASC").Offset(page * limit).Limit(limit).Find(&reports).Error
	return reports, err
}

// UpdateCommunityReportStatus atualiza o tratamento da denúncia; retorna as linhas afetadas.
func UpdateCommunityReportStatus(id, communityID uint64, status db_enums.ReportStatus, note string, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Model(&_db.Report{}).Where("id = ? AND community_id = ? AND community_status = ?", id, communityID, db_enums.ReportStatusOpen).
		Updates(map[string]interface{}{"community_status": status, "community_note": note})
	return res.RowsAffected, res.Error
}

// ExpireCommunityTempBans devolve ao status "saiu" os banidos cujo banimento venceu.
func ExpireCommunityTempBans(communityID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.CommunityMember{}).
		Where("community_id = ? AND status = ? AND banned_until <= now()", communityID, db_enums.CommunityMemberStatusTypeBanned).
		Updates(map[string]interface{}{"status": db_enums.CommunityMemberStatusTypeLeft, "banned_until": nil, "ban_reason": ""}).Error
}

// ListCommunityMembersByStatus lista os membros com o status dado, com o perfil carregado.
func ListCommunityMembersByStatus(communityID uint64, status db_enums.CommunityMemberStatusType, page, limit int, tx *gorm.DB) ([]_db.CommunityMember, error) {
	var members []_db.CommunityMember
	err := getWriteDB(tx).Preload("Profile").Where("community_id = ? AND status = ?", communityID, status).
		Order("joined_at ASC, profile_id ASC").Offset(page * limit).Limit(limit).Find(&members).Error
	return members, err
}

// ResolvePendingCommunityMember aceita/recusa um pedido de entrada; retorna as linhas afetadas.
func ResolvePendingCommunityMember(communityID, profileID uint64, status db_enums.CommunityMemberStatusType, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Model(&_db.CommunityMember{}).
		Where("community_id = ? AND profile_id = ? AND status = ?", communityID, profileID, db_enums.CommunityMemberStatusTypePending).
		Updates(map[string]interface{}{"status": status, "joined_at": time.Now()})
	return res.RowsAffected, res.Error
}

// AcceptPendingCommunityMembers aceita todos os pedidos de entrada pendentes.
func AcceptPendingCommunityMembers(communityID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.CommunityMember{}).
		Where("community_id = ? AND status = ?", communityID, db_enums.CommunityMemberStatusTypePending).
		Updates(map[string]any{"status": db_enums.CommunityMemberStatusTypeActive, "joined_at": time.Now()}).Error
}

// UpdateCommunity aplica as alterações e recarrega a comunidade em community.
func UpdateCommunity(community *_db.Community, updates map[string]interface{}, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if err := db.Model(&_db.Community{}).Where("id = ?", community.ID).Updates(updates).Error; err != nil {
		return err
	}
	return db.Where("id = ?", community.ID).First(community).Error
}

// DeleteCommunity apaga a comunidade.
func DeleteCommunity(id uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Delete(&_db.Community{}, "id = ?", id).Error
}

// FindCommunityMember devolve o membro (qualquer status); ProfileID == 0 se não existir.
func FindCommunityMember(communityID, profileID uint64, tx *gorm.DB) (*_db.CommunityMember, error) {
	var member _db.CommunityMember
	err := getWriteDB(tx).Where("community_id = ? AND profile_id = ?", communityID, profileID).Limit(1).Find(&member).Error
	return &member, err
}

// FindActiveCommunityMember devolve o membro ativo; ProfileID == 0 se não existir.
func FindActiveCommunityMember(communityID, profileID uint64, tx *gorm.DB) (*_db.CommunityMember, error) {
	var member _db.CommunityMember
	err := getWriteDB(tx).Where("community_id = ? AND profile_id = ? AND status = ?", communityID, profileID, db_enums.CommunityMemberStatusTypeActive).Limit(1).Find(&member).Error
	return &member, err
}

// SetCommunityMemberStatus troca o status do membro (limpando banimento quando sai/é desbanido).
func SetCommunityMemberStatus(communityID, profileID uint64, status db_enums.CommunityMemberStatusType, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.CommunityMember{}).Where("community_id = ? AND profile_id = ?", communityID, profileID).
		Update("status", status).Error
}

// UnbanCommunityMember tira o banimento: o membro volta ao status "saiu".
func UnbanCommunityMember(communityID, profileID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.CommunityMember{}).Where("community_id = ? AND profile_id = ?", communityID, profileID).
		Updates(map[string]interface{}{"status": db_enums.CommunityMemberStatusTypeLeft, "banned_until": nil, "ban_reason": ""}).Error
}

// BanCommunityMember bane o perfil (cria o registro se ele nunca foi membro).
func BanCommunityMember(communityID, profileID uint64, isMember bool, reason string, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if isMember {
		return db.Model(&_db.CommunityMember{}).Where("community_id = ? AND profile_id = ?", communityID, profileID).
			Updates(map[string]interface{}{"status": db_enums.CommunityMemberStatusTypeBanned, "banned_until": nil, "ban_reason": reason}).Error
	}
	return db.Create(&_db.CommunityMember{CommunityID: communityID, ProfileID: profileID, Status: db_enums.CommunityMemberStatusTypeBanned, BanReason: reason}).Error
}

// StripCommunityMemberPerms tira os cargos do perfil e zera as permissões concedidas por canal.
// As negações por canal continuam valendo.
func StripCommunityMemberPerms(communityID, profileID uint64, tx *gorm.DB) error {
	db := getWriteDB(tx)
	where := "community_id = ? AND profile_id = ?"
	if err := db.Where(where, communityID, profileID).Delete(&_db.CommunityMemberRole{}).Error; err != nil {
		return err
	}
	return db.Model(&_db.CommunityChannelMemberPerm{}).Where(where, communityID, profileID).Update("allowed_perms", 0).Error
}

// MuteCommunityMember silencia o membro até a data.
func MuteCommunityMember(communityID, profileID uint64, until time.Time, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.CommunityMember{}).Where("community_id = ? AND profile_id = ?", communityID, profileID).
		Update("muted_until", until).Error
}

// UnmuteCommunityMember tira o silêncio ativo; retorna as linhas afetadas.
func UnmuteCommunityMember(communityID, profileID uint64, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Model(&_db.CommunityMember{}).Where("community_id = ? AND profile_id = ? AND muted_until > now()", communityID, profileID).Update("muted_until", nil)
	return res.RowsAffected, res.Error
}

// DeleteCommunityMemberRole remove a atribuição de cargo.
func DeleteCommunityMemberRole(assignment *_db.CommunityMemberRole, tx *gorm.DB) error {
	return getWriteDB(tx).Delete(assignment).Error
}

// CreateCommunityChannel cria o canal.
func CreateCommunityChannel(channel *_db.CommunityChannel, tx *gorm.DB) error {
	return getWriteDB(tx).Create(channel).Error
}

// GetCommunityChannelRow devolve o canal sem filtro de permissão; ID == 0 se não existir.
func GetCommunityChannelRow(channelID, communityID uint64, tx *gorm.DB) (*_db.CommunityChannel, error) {
	var ch _db.CommunityChannel
	err := getWriteDB(tx).Where("id = ? AND community_id = ?", channelID, communityID).Limit(1).Find(&ch).Error
	return &ch, err
}

// GetCommunityChannelStub devolve só id e community_id do canal; ID == 0 se não existir.
func GetCommunityChannelStub(channelID uint64, tx *gorm.DB) (*_db.CommunityChannel, error) {
	var ch _db.CommunityChannel
	err := getWriteDB(tx).Select("id", "community_id").Where("id = ?", channelID).Limit(1).Find(&ch).Error
	return &ch, err
}

// UpdateCommunityChannel aplica as alterações e recarrega o canal em channel.
func UpdateCommunityChannel(channel *_db.CommunityChannel, communityID uint64, updates map[string]interface{}, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if err := db.Model(channel).Updates(updates).Error; err != nil {
		return err
	}
	return db.First(channel, "id = ? AND community_id = ?", channel.ID, communityID).Error
}

// DeleteCommunityChannelCascade apaga o canal e solta as postagens do canal e dos subcanais
// (marcadas como apagadas, para a exclusão do canal não apagar as linhas de vez).
func DeleteCommunityChannelCascade(communityID, channelID uint64, tx *gorm.DB) error {
	db := getWriteDB(tx)
	ids := []uint64{channelID}
	for frontier := ids; len(frontier) > 0; {
		var children []uint64
		if err := db.Model(&_db.CommunityChannel{}).Where("parent_id IN ? AND community_id = ?", frontier, communityID).Pluck("id", &children).Error; err != nil {
			return err
		}
		ids = append(ids, children...)
		frontier = children
	}
	if err := db.Model(&_db.Post{}).Where("community_channel_id IN ? AND deleted = false", ids).
		Updates(map[string]interface{}{"deleted": true, "deleted_at": time.Now()}).Error; err != nil {
		return err
	}
	if err := db.Model(&_db.Post{}).Where("community_channel_id IN ?", ids).Update("community_channel_id", nil).Error; err != nil {
		return err
	}
	return db.Delete(&_db.CommunityChannel{}, "id = ? AND community_id = ?", channelID, communityID).Error
}

// CountCommunityRolesAtPosition conta cargos na posição, ignorando excludeRoleID (0 = nenhum).
func CountCommunityRolesAtPosition(communityID uint64, position uint8, excludeRoleID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	q := getWriteDB(tx).Model(&_db.CommunityRole{}).Where("community_id = ? AND position = ?", communityID, position)
	if excludeRoleID != 0 {
		q = q.Where("id <> ?", excludeRoleID)
	}
	err := q.Count(&n).Error
	return n, err
}

// CreateCommunityRole cria o cargo.
func CreateCommunityRole(role *_db.CommunityRole, tx *gorm.DB) error {
	return getWriteDB(tx).Create(role).Error
}

// UpdateCommunityRole aplica as alterações e recarrega o cargo em role.
func UpdateCommunityRole(role *_db.CommunityRole, communityID uint64, updates map[string]interface{}, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if err := db.Model(role).Updates(updates).Error; err != nil {
		return err
	}
	return db.First(role, "id = ? AND community_id = ?", role.ID, communityID).Error
}

// DeleteCommunityRole apaga o cargo.
func DeleteCommunityRole(roleID, communityID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Delete(&_db.CommunityRole{}, "id = ? AND community_id = ?", roleID, communityID).Error
}

// GetCommunityPostNotDeleted devolve a postagem da comunidade não apagada; ID == 0 se não existir.
func GetCommunityPostNotDeleted(postID, communityID uint64, tx *gorm.DB) (*_db.Post, error) {
	var post _db.Post
	err := getWriteDB(tx).Where("id = ? AND community_id = ? AND deleted = ?", postID, communityID, false).Limit(1).Find(&post).Error
	return &post, err
}

// CountMemberHigherRoles conta os cargos do perfil acima de membro.
func CountMemberHigherRoles(communityID, profileID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getWriteDB(tx).Raw(`SELECT COUNT(*) FROM community_member_roles mr JOIN community_roles r ON r.id = mr.community_role_id
		WHERE mr.community_id = ? AND mr.profile_id = ? AND r.position < ?`, communityID, profileID, db_enums.CommunityRoleMember).Scan(&n).Error
	return n, err
}

// HideCommunityPost marca a postagem como removida pela comunidade.
func HideCommunityPost(post *_db.Post, now time.Time, tx *gorm.DB) error {
	return getWriteDB(tx).Model(post).Updates(map[string]interface{}{"deleted": true, "deleted_at": now, "removed_by": db_enums.PostRemovedByCommunity}).Error
}

// RestoreCommunityPost desfaz a remoção feita pela comunidade; retorna as linhas afetadas.
func RestoreCommunityPost(postID, communityID uint64, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Model(&_db.Post{}).Where("id = ? AND community_id = ? AND deleted AND removed_by = ?", postID, communityID, db_enums.PostRemovedByCommunity).
		Updates(map[string]interface{}{"deleted": false, "deleted_at": nil, "removed_by": ""})
	return res.RowsAffected, res.Error
}

// GetPostAuthorID devolve o perfil autor da postagem (0 se não existir).
func GetPostAuthorID(postID uint64, tx *gorm.DB) (uint64, error) {
	var post _db.Post
	err := getWriteDB(tx).Select("profile_id").Where("id = ?", postID).Limit(1).Find(&post).Error
	return post.ProfileID, err
}

// GetPostStub devolve id, profile_id e community_id da postagem; ID == 0 se não existir.
func GetPostStub(postID interface{}, tx *gorm.DB) (*_db.Post, error) {
	var post _db.Post
	err := getWriteDB(tx).Select("id", "profile_id", "community_id").Where("id = ?", postID).Limit(1).Find(&post).Error
	return &post, err
}

// GetFragmentStub devolve id e post_id do fragmento; ID == 0 se não existir.
func GetFragmentStub(fragmentID interface{}, tx *gorm.DB) (*_db.PostFragment, error) {
	var fragment _db.PostFragment
	err := getWriteDB(tx).Select("id", "post_id").Where("id = ?", fragmentID).Limit(1).Find(&fragment).Error
	return &fragment, err
}

// ListChannelRolePerms lista as sobrescritas de cargo do canal.
func ListChannelRolePerms(channelID uint64, tx *gorm.DB) ([]_db.CommunityChannelRolePerm, error) {
	var perms []_db.CommunityChannelRolePerm
	err := getWriteDB(tx).Preload("CommunityRole").Where("community_channel_id = ?", channelID).Find(&perms).Error
	return perms, err
}

// ListChannelMemberPerms lista as sobrescritas de membro do canal.
func ListChannelMemberPerms(channelID, communityID uint64, tx *gorm.DB) ([]_db.CommunityChannelMemberPerm, error) {
	var perms []_db.CommunityChannelMemberPerm
	err := getWriteDB(tx).Preload("CommunityMember.Profile").Where("community_channel_id = ? AND community_id = ?", channelID, communityID).Find(&perms).Error
	return perms, err
}

// GetChannelRolePerm devolve a sobrescrita do cargo (zerada se não houver).
func GetChannelRolePerm(channelID, roleID uint64, tx *gorm.DB) (*_db.CommunityChannelRolePerm, error) {
	var p _db.CommunityChannelRolePerm
	err := getWriteDB(tx).Where("community_channel_id = ? AND community_role_id = ?", channelID, roleID).Limit(1).Find(&p).Error
	return &p, err
}

// DeleteChannelRolePerm remove a sobrescrita do cargo.
func DeleteChannelRolePerm(channelID, roleID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Delete(&_db.CommunityChannelRolePerm{}, "community_channel_id = ? AND community_role_id = ?", channelID, roleID).Error
}

// SaveChannelRolePerm grava a sobrescrita do cargo.
func SaveChannelRolePerm(p *_db.CommunityChannelRolePerm, tx *gorm.DB) error {
	return getWriteDB(tx).Save(p).Error
}

// GetChannelMemberPerm devolve a sobrescrita do membro (zerada se não houver).
func GetChannelMemberPerm(channelID, communityID, profileID uint64, tx *gorm.DB) (*_db.CommunityChannelMemberPerm, error) {
	var p _db.CommunityChannelMemberPerm
	err := getWriteDB(tx).Where("community_channel_id = ? AND community_id = ? AND profile_id = ?", channelID, communityID, profileID).Limit(1).Find(&p).Error
	return &p, err
}

// DeleteChannelMemberPerm remove a sobrescrita do membro.
func DeleteChannelMemberPerm(channelID, communityID, profileID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Delete(&_db.CommunityChannelMemberPerm{}, "community_channel_id = ? AND community_id = ? AND profile_id = ?", channelID, communityID, profileID).Error
}

// SaveChannelMemberPerm grava a sobrescrita do membro.
func SaveChannelMemberPerm(p *_db.CommunityChannelMemberPerm, tx *gorm.DB) error {
	return getWriteDB(tx).Save(p).Error
}
