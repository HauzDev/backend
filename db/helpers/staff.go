package db_helpers

import (
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// Admins e o Dono da plataforma passam por todos os filtros de permissão, visibilidade e suspensão.

// IsStaffProfile: o perfil é o perfil pessoal de um Admin ou do Dono.
func IsStaffProfile(profileID uint64, data *gorm.DB) (bool, error) {
	if profileID == 0 {
		return false, nil
	}
	var n int64
	err := getReadDB(data).Model(&_db.User{}).Where("profile_id = ? AND role >= ?", profileID, uint64(db_enums.UserRoleAdmin)).Count(&n).Error
	return n > 0, err
}

// ViewerMember é o registro de membro usado para resolver o acesso de quem está vendo. Para Admins que
// não são membros devolve um registro só em memória; nunca use para o alvo de uma ação.
func ViewerMember(community *_db.Community, profile *_db.Profile, data *gorm.DB) (*_db.CommunityMember, error) {
	member, err := GetCommunityMemberByProfile(community, profile, data)
	if err != nil || member != nil {
		return member, err
	}
	if staff, err := IsStaffProfile(profile.ID, data); err != nil || !staff {
		return nil, err
	}
	return &_db.CommunityMember{CommunityID: community.ID, ProfileID: profile.ID}, nil
}

// OrganizationSuspendedByProfile: o perfil é de uma organização suspensa.
func OrganizationSuspendedByProfile(profileID uint64, data *gorm.DB) (bool, error) {
	var org _db.Organization
	if err := getReadDB(data).Where("profile_id = ?", profileID).Limit(1).Find(&org).Error; err != nil {
		return false, err
	}
	return org.IsSuspended(), nil
}

// CommunitySuspended lê a suspensão direto do banco.
func CommunitySuspended(communityID uint64, data *gorm.DB) (bool, error) {
	var community _db.Community
	if err := getReadDB(data).Where("id = ?", communityID).Limit(1).Find(&community).Error; err != nil {
		return false, err
	}
	return community.IsSuspended(), nil
}
