package db_helpers

import (
	"errors"

	"gorm.io/gorm"

	. "hauz.dev/api/db/tables"
)

func ListCommunityRoles(community *Community, data *gorm.DB) ([]*CommunityRole, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if community == nil || community.ID == 0 {
		return nil, errors.New("Community é nulo")
	}
	var roles []*CommunityRole
	err := db.Where("community_id = ?", community.ID).Order("position ASC").Find(&roles).Error
	if err != nil {
		return nil, err
	}
	return roles, nil
}

func GetCommunityRoleByID(id uint64, community *Community, data *gorm.DB) (*CommunityRole, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if community == nil || community.ID == 0 || id == 0 {
		return nil, errors.New("Community ou role inválido")
	}
	var role CommunityRole
	err := db.Where("id = ? AND community_id = ?", id, community.ID).First(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func GetCommunityMemberRole(community *Community, member *CommunityMember, role *CommunityRole, data *gorm.DB) (*CommunityMemberRole, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if community == nil || member == nil || role == nil {
		return nil, errors.New("Community, member ou role inválido")
	}
	var assignment CommunityMemberRole
	err := db.Where("community_id = ? AND profile_id = ? AND community_role_id = ?", community.ID, member.ProfileID, role.ID).First(&assignment).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &assignment, nil
}

func GiveCommunityRoleToMember(community *Community, member *CommunityMember, role *CommunityRole, data *gorm.DB) error {
	db := getWriteDB(data)
	if db == nil {
		return errors.New("DB não disponível")
	}
	if community == nil || community.ID == 0 || member == nil || member.ProfileID == 0 || role == nil || role.ID == 0 {
		return errors.New("Community, Member ou Role é nulo")
	}
	var existing int64
	err := db.Model(&CommunityMemberRole{}).Where("community_id = ? AND profile_id = ? AND community_role_id = ?", community.ID, member.ProfileID, role.ID).Count(&existing).Error
	if err != nil {
		return err
	}
	if existing > 0 {
		return errors.New("O membro já possui essa função")
	}
	newMemberRole := CommunityMemberRole{
		CommunityID:     community.ID,
		ProfileID:       member.ProfileID,
		CommunityRoleID: role.ID,
	}
	err = db.Create(&newMemberRole).Error
	if err != nil {
		return err
	}
	return nil
}
