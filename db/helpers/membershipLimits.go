package db_helpers

import (
	"net/http"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	. "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/errorz"
)

const (
	// MaxCommunitiesPerProfile: comunidades em que um perfil pode estar (ativo ou com pedido pendente).
	MaxCommunitiesPerProfile = 500
	// MaxOrganizationsPerUser: organizações em que um usuário pode estar (convites aceitos).
	MaxOrganizationsPerUser = 100
)

// CheckCommunityLimit falha com 403 LimitReached se o perfil já está em comunidades demais.
// Quem saiu ou foi banido não conta; só vale conferir ao entrar ou criar.
func CheckCommunityLimit(profileID uint64, tx *gorm.DB) error {
	var n int64
	err := tx.Model(&CommunityMember{}).Where("profile_id = ? AND status IN ?", profileID,
		[]db_enums.CommunityMemberStatusType{db_enums.CommunityMemberStatusTypeActive, db_enums.CommunityMemberStatusTypePending}).
		Count(&n).Error
	if err != nil {
		return err
	}
	if n >= MaxCommunitiesPerProfile {
		return &errorz.TypedTxErr{Status: http.StatusForbidden, Code: api_errors.LimitReached}
	}
	return nil
}

// CheckOrganizationLimit falha com 403 LimitReached se o usuário já está em organizações demais.
// Convites pendentes não contam: só ao aceitar ou criar.
func CheckOrganizationLimit(userID uint64, tx *gorm.DB) error {
	var n int64
	if err := tx.Model(&OrganizationMember{}).Where("user_id = ? AND status = ?", userID, "accepted").Count(&n).Error; err != nil {
		return err
	}
	if n >= MaxOrganizationsPerUser {
		return &errorz.TypedTxErr{Status: http.StatusForbidden, Code: api_errors.LimitReached}
	}
	return nil
}
