package db_helpers

import (
	"errors"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// GetFollow devolve o registro de seguimento follower -> following, ou nil se não existir.
func GetFollow(followerID, followingID uint64, data *gorm.DB) (*_db.ProfileFollow, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var f _db.ProfileFollow
	err := db.Where("follower_id = ? AND following_id = ?", followerID, followingID).First(&f).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &f, nil
}

func IsFollowing(followerID, followingID uint64, data *gorm.DB) (bool, error) {
	f, err := GetFollow(followerID, followingID, data)
	if err != nil {
		return false, err
	}
	return f != nil && f.Status == "accepted", nil
}

// AreFriends: amigos são perfis que se seguem mutuamente (ambos aceitos).
func AreFriends(a, b uint64, data *gorm.DB) (bool, error) {
	db := getReadDB(data)
	var n int64
	err := db.Model(&_db.ProfileFollow{}).Where("((follower_id = ? AND following_id = ?) OR (follower_id = ? AND following_id = ?)) AND status = ?", a, b, b, a, "accepted").Count(&n).Error
	return n == 2, err
}

// AreBestFriends: amigos que se marcaram mutuamente como melhores amigos.
func AreBestFriends(a, b uint64, data *gorm.DB) (bool, error) {
	db := getReadDB(data)
	var n int64
	err := db.Model(&_db.ProfileFollow{}).Where("((follower_id = ? AND following_id = ?) OR (follower_id = ? AND following_id = ?)) AND status = ? AND is_best_friend = true", a, b, b, a, "accepted").Count(&n).Error
	return n == 2, err
}

// AudienceAllows verifica se viewerID faz parte do público definido por owner.
// O próprio dono sempre faz parte do público.
func AudienceAllows(owner *_db.Profile, viewerID uint64, audience db_enums.ProfileAudience, data *gorm.DB) (bool, error) {
	ok, err := audienceAllows(owner, viewerID, audience, data)
	if err != nil || ok {
		return ok, err
	}
	return IsStaffProfile(viewerID, data)
}

func audienceAllows(owner *_db.Profile, viewerID uint64, audience db_enums.ProfileAudience, data *gorm.DB) (bool, error) {
	if owner == nil {
		return false, nil
	}
	if viewerID != 0 && viewerID == owner.ID {
		return true, nil
	}
	switch audience {
	case db_enums.ProfileAudienceEveryone, "":
		return true, nil
	case db_enums.ProfileAudienceNobody:
		return false, nil
	}
	if viewerID == 0 {
		return false, nil
	}
	switch audience {
	case db_enums.ProfileAudienceFollowers:
		return IsFollowing(viewerID, owner.ID, data)
	case db_enums.ProfileAudienceFriends:
		return AreFriends(viewerID, owner.ID, data)
	case db_enums.ProfileAudienceBestFriends:
		return AreBestFriends(viewerID, owner.ID, data)
	}
	return false, nil
}

// CanSeeProfileContent: perfis privados só mostram conteúdo (postagens, reconhecimentos, relações) para
// seguidores aceitos.
func CanSeeProfileContent(owner *_db.Profile, viewerID uint64, data *gorm.DB) (bool, error) {
	ok, err := canSeeProfileContent(owner, viewerID, data)
	if err != nil || ok {
		return ok, err
	}
	return IsStaffProfile(viewerID, data)
}

func canSeeProfileContent(owner *_db.Profile, viewerID uint64, data *gorm.DB) (bool, error) {
	if owner == nil {
		return false, nil
	}
	if !owner.IsPrivate || viewerID == owner.ID {
		return true, nil
	}
	if viewerID == 0 {
		return false, nil
	}
	return IsFollowing(viewerID, owner.ID, data)
}
