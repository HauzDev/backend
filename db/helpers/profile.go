package db_helpers

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
)

func GetUserByProfile(profile _db.Profile, data *gorm.DB) (*_db.User, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var user _db.User
	err := db.Where("profile_id = ?", profile.ID).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func GetProfileByUser(user *_db.User, data *gorm.DB) (*_db.Profile, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if user.ProfileID == nil || *user.ProfileID == uint64(0) {
		return nil, nil
	}
	var profile _db.Profile
	err := db.Where("id = ?", user.ProfileID).First(&profile).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

func GetOrganizationByProfile(profile _db.Profile, data *gorm.DB) (*_db.Organization, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var org _db.Organization
	err := db.Where("profile_id = ?", profile.ID).First(&org).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &org, nil
}

func GetProfileByUsername(username string, data *gorm.DB) (*_db.Profile, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var profile _db.Profile
	err := db.Where("lc_username = ?", strings.ToLower(strings.TrimSpace(username))).First(&profile).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

func GetProfileByID(id uint64, data *gorm.DB) (*_db.Profile, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var profile _db.Profile
	err := db.Where("id = ?", id).First(&profile).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

type UserHasAccessToProfileType struct {
	Access bool
	IsUser bool
	IsOrg  bool
	Org    *_db.Organization
	Err    error
}

func UserHasAccessToProfile(user *_db.User, profile *_db.Profile, data *gorm.DB) UserHasAccessToProfileType {
	db := getReadDB(data)
	if db == nil {
		return UserHasAccessToProfileType{Access: false, IsUser: false, IsOrg: false, Org: nil, Err: errors.New("DB não disponível")}
	}

	if user == nil || profile == nil || profile.ID == 0 || user.ProfileID == nil || *user.ProfileID == uint64(0) {
		return UserHasAccessToProfileType{Access: false, IsUser: false, IsOrg: false, Org: nil, Err: nil}
	}

	if *user.ProfileID == profile.ID {
		return UserHasAccessToProfileType{Access: true, IsUser: true, IsOrg: false, Org: nil, Err: nil}
	}

	{

		org, err := GetOrganizationByProfile(*profile, db)
		if err == nil {
			if org != nil && org.ID != 0 {
				orgmember, err := IsUserOrganizationMember(user, org, db)
				if err == nil && orgmember {
					return UserHasAccessToProfileType{Access: true, IsUser: false, IsOrg: true, Org: org, Err: nil}
				}
			}
		}
	}

	return UserHasAccessToProfileType{Access: false, IsUser: false, IsOrg: false, Org: nil, Err: nil}
}
