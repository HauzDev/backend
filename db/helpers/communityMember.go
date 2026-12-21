package db_helpers

import (
	"errors"
	"slices"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/extra"

	. "hauz.dev/api/db/tables"
)

func GetCommunityMemberByProfile(community *Community, profile *Profile, data *gorm.DB) (*CommunityMember, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if community == nil || community.ID == 0 || profile == nil || profile.ID == 0 {
		return nil, errors.New("Community ou Profile é nulo")
	}

	if err := ExpireCommunityBan(community.ID, profile.ID, db); err != nil {
		return nil, err
	}
	var member CommunityMember
	err := db.Where("community_id = ? AND profile_id = ?", community.ID, profile.ID).
		Preload("Roles").
		Preload("Roles.CommunityRole").
		First(&member).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	roleIDs := make([]string, 0, len(member.Roles))
	slices.SortFunc(member.Roles, func(a, b CommunityMemberRole) int {
		return int(a.CommunityRole.Position) - int(b.CommunityRole.Position)
	})
	for _, role := range member.Roles {
		roleIDs = append(roleIDs, extra.ConvUint64ToString(role.CommunityRoleID))
	}
	member.RoleIDS = &roleIDs

	return &member, nil
}

func DoesProfileAreCommunityMember(community *Community, profile *Profile, data *gorm.DB) (bool, error) {
	db := getReadDB(data)
	if db == nil {
		return false, errors.New("DB não disponível")
	}
	if community == nil || community.ID == 0 || profile == nil || profile.ID == 0 {
		return false, errors.New("Community ou Profile é nulo")
	}

	var count int64
	err := db.Model(&CommunityMember{}).Where("community_id = ? AND profile_id = ?", community.ID, profile.ID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func CanProfileAccessCommunityMetadata(community *Community, profile *Profile, data *gorm.DB) (bool, error) {
	db := getReadDB(data)
	if db == nil {
		return false, errors.New("DB não disponível")
	}
	if community == nil || community.ID == 0 {
		return false, errors.New("Community é nulo")
	}
	if profile != nil {
		if staff, err := IsStaffProfile(profile.ID, db); err != nil || staff {
			return staff, err
		}
	}
	if suspended, err := CommunitySuspended(community.ID, db); err != nil || suspended {
		return false, err
	}
	if community.Visibility == db_enums.CommunityVisibilityTypeAuthed && (profile == nil || profile.ID == 0) {
		return false, nil
	}
	if community.Visibility == db_enums.CommunityVisibilityTypePrivate {
		if profile == nil || profile.ID == 0 {
			return false, nil
		}
		var count int64
		err := db.Model(&CommunityMember{}).Where("community_id = ? AND profile_id = ? AND status = ?", community.ID, profile.ID, db_enums.CommunityMemberStatusTypeActive).Count(&count).Error
		return count > 0, err
	}
	return true, nil
}

func JoinCommunity(community *Community, profile *Profile, data *gorm.DB) error {
	db := getWriteDB(data)
	if db == nil || community == nil || profile == nil || community.ID == 0 || profile.ID == 0 {
		return errors.New("Comunidade ou perfil inválido")
	}
	suspended, err := CommunitySuspended(community.ID, db)
	if err != nil {
		return err
	}
	if suspended {
		if staff, err := IsStaffProfile(profile.ID, db); err != nil {
			return err
		} else if !staff {
			return errors.New("Comunidade suspensa")
		}
	}
	status := db_enums.CommunityMemberStatusTypeActive
	if community.Visibility == db_enums.CommunityVisibilityTypePrivate {
		status = db_enums.CommunityMemberStatusTypePending
	}
	if err := ExpireCommunityBan(community.ID, profile.ID, db); err != nil {
		return err
	}
	var member CommunityMember
	err = db.Where("community_id = ? AND profile_id = ?", community.ID, profile.ID).First(&member).Error
	if err == nil {
		if member.Status == db_enums.CommunityMemberStatusTypeBanned {
			return errors.New("Membro banido da comunidade")
		}
		if member.Status == db_enums.CommunityMemberStatusTypeActive || member.Status == db_enums.CommunityMemberStatusTypePending {
			return nil
		}
		if err := CheckCommunityLimit(profile.ID, db); err != nil {
			return err
		}
		return db.Model(&member).Update("status", status).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if err := CheckCommunityLimit(profile.ID, db); err != nil {
		return err
	}
	return db.Create(&CommunityMember{CommunityID: community.ID, ProfileID: profile.ID, Status: status}).Error
}

func LeaveCommunity(community *Community, profile *Profile, data *gorm.DB) error {
	db := getWriteDB(data)
	if db == nil || community == nil || profile == nil || community.ID == 0 || profile.ID == 0 {
		return errors.New("Comunidade ou perfil inválido")
	}
	// Um app que sai deixa de estar instalado (e perde o cargo protegido).
	if err := AppLeftCommunity(community.ID, profile.ID, db); err != nil {
		return err
	}
	return db.Model(&CommunityMember{}).Where("community_id = ? AND profile_id = ? AND status IN ?", community.ID, profile.ID, []db_enums.CommunityMemberStatusType{db_enums.CommunityMemberStatusTypeActive, db_enums.CommunityMemberStatusTypePending}).Update("status", db_enums.CommunityMemberStatusTypeLeft).Error
}

func ListCommunityMembers(community *Community, page, limit int, data *gorm.DB) ([]*CommunityMember, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if community == nil || community.ID == 0 {
		return nil, errors.New("Community é nulo")
	}

	var members []*CommunityMember
	err := db.Where("community_id = ? AND status = ?", community.ID, db_enums.CommunityMemberStatusTypeActive).
		Preload("Roles").
		Preload("Roles.CommunityRole").
		Preload("Profile").
		Order("joined_at ASC, profile_id ASC").Offset(page * limit).Limit(limit).
		Find(&members).Error
	if err != nil {
		return nil, err
	}

	for _, member := range members {
		roleIDs := make([]string, 0, len(member.Roles))
		slices.SortFunc(member.Roles, func(a, b CommunityMemberRole) int {
			return int(a.CommunityRole.Position) - int(b.CommunityRole.Position)
		})
		for _, role := range member.Roles {
			roleIDs = append(roleIDs, extra.ConvUint64ToString(role.CommunityRoleID))
		}
		member.RoleIDS = &roleIDs

		member.RoleIDS = &roleIDs
	}
	return members, nil
}
