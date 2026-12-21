package db_helpers

import (
	"errors"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

func GetProfileCommunityRoles(profile *_db.Profile, community *_db.Community, data *gorm.DB) ([]_db.CommunityRole, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if profile == nil || profile.ID == 0 || community == nil || community.ID == 0 {
		return nil, errors.New("Profile ou Community é nulo")
	}

	staff, err := IsStaffProfile(profile.ID, db)
	if err != nil {
		return nil, err
	}
	if staff {
		return []_db.CommunityRole{{
			CommunityID: community.ID, Community: *community, Name: "Administração da plataforma",
			Position: db_enums.CommunityRoleOwner, Permissions: db_enums.CommunityPermAdmin,
		}}, nil
	}
	suspended, err := CommunitySuspended(community.ID, db)
	if err != nil {
		return nil, err
	}
	if suspended {
		return []_db.CommunityRole{{CommunityID: community.ID, Name: "Convidado", Position: db_enums.CommunityRoleGuest}}, nil
	}

	var roles []_db.CommunityRole
	activeMember := db.Model(&_db.CommunityMember{}).
		Select("1").
		Where("profile_id = ? AND community_id = ? AND status = ?", profile.ID, community.ID, db_enums.CommunityMemberStatusTypeActive)
	memberRoleIDs := db.Model(&_db.CommunityMemberRole{}).
		Select("community_role_id").
		Where("profile_id = ? AND community_id = ? AND EXISTS (?)", profile.ID, community.ID, activeMember)
	memberExists := db.Model(&_db.CommunityMember{}).
		Select("1").
		Where("profile_id = ? AND community_id = ? AND status = ?", profile.ID, community.ID, db_enums.CommunityMemberStatusTypeActive)
	err = db.Where(
		"community_id = ? AND (id IN (?) OR position = ? OR (position = ? AND EXISTS (?)))",
		community.ID,
		memberRoleIDs,
		db_enums.CommunityRoleGuest,
		db_enums.CommunityRoleMember,
		memberExists,
	).Find(&roles).Error
	if err != nil {
		return nil, err
	}

	hasGuestRole := false
	for _, role := range roles {
		if role.Position == db_enums.CommunityRoleGuest {
			hasGuestRole = true
			break
		}
	}
	if !hasGuestRole {
		var guestRole = _db.CommunityRole{
			CommunityID: community.ID,
			Community:   *community,
			Name:        "Convidado",
			Position:    db_enums.CommunityRoleGuest,
			Permissions: 0,
		}
		roles = append(roles, guestRole)
	}
	return roles, nil
}
func GetProfileCommunityPermsByRoles(roles []_db.CommunityRole) db_enums.CommunityPerm {
	var perms db_enums.CommunityPerm = 0
	for _, role := range roles {
		perms |= role.Permissions
	}
	return perms
}

func ProfileHasPermissionCommunity(perm_flags db_enums.CommunityPerm, perm db_enums.CommunityPerm) bool {
	return perm_flags&perm != 0 || perm_flags&db_enums.CommunityPermAdmin != 0
}

func ProfileCanPostCommunity(profile *_db.Profile, community *_db.Community, data *gorm.DB) bool {
	return ProfileHasCommunityPermission(profile, community, db_enums.CommunityPermPost, data)
}

func ProfileHasCommunityPermission(profile *_db.Profile, community *_db.Community, permission db_enums.CommunityPerm, data *gorm.DB) bool {
	db := getReadDB(data)
	if db == nil {
		return false
	}

	roles, err := GetProfileCommunityRoles(profile, community, data)
	if err != nil || roles == nil {
		return false
	}
	perms := GetProfileCommunityPermsByRoles(roles)
	return ProfileHasPermissionCommunity(perms, permission)
}
