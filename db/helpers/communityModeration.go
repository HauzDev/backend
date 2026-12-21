package db_helpers

import (
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// ExpireCommunityBan tira o banimento temporário que já venceu.
func ExpireCommunityBan(communityID, profileID uint64, data *gorm.DB) error {
	return getWriteDB(data).Model(&_db.CommunityMember{}).
		Where("community_id = ? AND profile_id = ? AND status = ? AND banned_until <= now()", communityID, profileID, db_enums.CommunityMemberStatusTypeBanned).
		Updates(map[string]interface{}{"status": db_enums.CommunityMemberStatusTypeLeft, "banned_until": nil, "ban_reason": ""}).Error
}

// communityRank: menor posição de cargo do perfil (0 é o dono). Vale mesmo para quem saiu ou está banido.
func communityRank(community *_db.Community, profileID uint64, data *gorm.DB) (int, error) {
	// Admins da plataforma ficam acima até do dono.
	if staff, err := IsStaffProfile(profileID, data); err != nil || staff {
		return -1, err
	}
	if community.OwnerID == profileID {
		return db_enums.CommunityRoleOwner, nil
	}
	var rank int
	err := getReadDB(data).Raw(`SELECT COALESCE(MIN(r.position), ?) FROM community_member_roles mr
		JOIN community_roles r ON r.id = mr.community_role_id
		WHERE mr.community_id = ? AND mr.profile_id = ?`, db_enums.CommunityRoleMember, community.ID, profileID).Scan(&rank).Error
	return rank, err
}

// OutranksInCommunity: actor está estritamente acima de target na hierarquia de cargos.
func OutranksInCommunity(community *_db.Community, actorID, targetID uint64, data *gorm.DB) (bool, error) {
	if community.OwnerID == targetID {
		if staff, err := IsStaffProfile(actorID, data); err != nil || !staff {
			return false, err
		}
	}
	a, err := communityRank(community, actorID, data)
	if err != nil {
		return false, err
	}
	t, err := communityRank(community, targetID, data)
	if err != nil {
		return false, err
	}
	return a < t, nil
}

// CanInteractInPostCommunity: banidos e mutados não curtem, votam, repostam nem citam postagens da comunidade.
func CanInteractInPostCommunity(post *_db.Post, profileID uint64, data *gorm.DB) (bool, error) {
	if post == nil || post.CommunityID == nil {
		return true, nil
	}
	restricted, err := ProfileRestrictedInCommunity(*post.CommunityID, profileID, data)
	return !restricted, err
}
