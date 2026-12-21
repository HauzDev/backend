package db_helpers

import (
	"errors"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// TransferCommunityOwnership passa o cargo de dono (e o OwnerID) de quem é dono hoje para newOwnerID.
// O antigo dono continua membro, sem o cargo. Só o dono tem o cargo de dono.
func TransferCommunityOwnership(community *_db.Community, newOwnerID uint64, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if db == nil || community == nil || community.ID == 0 || newOwnerID == 0 {
		return errors.New("Comunidade ou perfil inválido")
	}
	var ownerRole _db.CommunityRole
	if err := db.Where("community_id = ? AND position = ?", community.ID, db_enums.CommunityRoleOwner).Limit(1).Find(&ownerRole).Error; err != nil {
		return err
	}
	if ownerRole.ID == 0 {
		return errors.New("Comunidade sem cargo de dono")
	}
	if err := db.Where("community_id = ? AND community_role_id = ?", community.ID, ownerRole.ID).Delete(&_db.CommunityMemberRole{}).Error; err != nil {
		return err
	}
	if err := db.Create(&_db.CommunityMemberRole{CommunityID: community.ID, ProfileID: newOwnerID, CommunityRoleID: ownerRole.ID}).Error; err != nil {
		return err
	}
	if err := db.Model(&_db.Community{}).Where("id = ?", community.ID).Update("owner_id", newOwnerID).Error; err != nil {
		return err
	}
	community.OwnerID = newOwnerID
	return nil
}
