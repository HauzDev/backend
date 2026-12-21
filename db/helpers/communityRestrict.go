package db_helpers

import (
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// ProfileRestrictedInCommunity indica se o perfil está banido ou mutado na comunidade.
func ProfileRestrictedInCommunity(communityID uint64, profileID uint64, data *gorm.DB) (bool, error) {
	db := getReadDB(data)
	if staff, err := IsStaffProfile(profileID, db); err != nil || staff {
		return false, err
	}
	if suspended, err := CommunitySuspended(communityID, db); err != nil || suspended {
		return suspended, err
	}
	if err := ExpireCommunityBan(communityID, profileID, db); err != nil {
		return false, err
	}
	var member _db.CommunityMember
	if err := db.Where("community_id = ? AND profile_id = ?", communityID, profileID).Limit(1).Find(&member).Error; err != nil {
		return false, err
	}
	if member.ProfileID == 0 {
		return false, nil
	}
	if member.Status == db_enums.CommunityMemberStatusTypeBanned {
		return true, nil
	}
	return member.MutedUntil != nil && member.MutedUntil.After(time.Now()), nil
}
