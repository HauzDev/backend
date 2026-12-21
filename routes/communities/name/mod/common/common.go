// Package communities_mod_common reúne o que as rotas de /communities/:name/mod compartilham.
package communities_mod_common

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

const (
	ModTargetNotFound = 1001

	// Ações de auditoria (1 a 7 ficam em mod/posts e mod/user).
	AuditRequestApproved uint64 = 8
	AuditRequestRejected uint64 = 9
	AuditReportHandled   uint64 = 10
)

// RequireCommunityPerm exige conta, perfil, comunidade existente e a permissão informada.
func RequireCommunityPerm(c *gin.Context, tx *gorm.DB, perm db_enums.CommunityPerm) (*tables.User, *tables.Profile, *tables.Community, error) {
	user, profile, err := shared.AuthProfile(c, tx)
	if err != nil {
		return nil, nil, nil, err
	}
	community, err := db_helpers.GetCommunityByName(strings.TrimSpace(c.Param("name")), tx)
	if err != nil {
		return nil, nil, nil, err
	}
	if community == nil {
		return nil, nil, nil, shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
	}
	if !db_helpers.ProfileHasCommunityPermission(profile, community, perm, tx) {
		return nil, nil, nil, shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
	}
	return user, profile, community, nil
}

// PendingRequest resolve o pedido pendente de :username para status (ativo ou saiu) e devolve quem age,
// a comunidade e o perfil de quem pediu.
func PendingRequest(c *gin.Context, status db_enums.CommunityMemberStatusType, tx *gorm.DB) (*tables.User, *tables.Community, *tables.Profile, error) {
	user, _, community, err := RequireCommunityPerm(c, tx, db_enums.CommunityPermManageMembers)
	if err != nil {
		return nil, nil, nil, err
	}
	target, err := db_helpers.GetProfileByUsername(c.Param("username"), tx)
	if err != nil {
		return nil, nil, nil, err
	}
	if target == nil {
		return nil, nil, nil, shared.Err(http.StatusNotFound, ModTargetNotFound)
	}
	affected, err := db_helpers.ResolvePendingCommunityMember(community.ID, target.ID, status, tx)
	if err != nil {
		return nil, nil, nil, err
	}
	if affected == 0 {
		return nil, nil, nil, shared.Err(http.StatusNotFound, ModTargetNotFound)
	}
	return user, community, target, nil
}

// MembersWithStatus lista os membros com o status pedido (banimentos temporários vencidos saem antes).
func MembersWithStatus(c *gin.Context, status db_enums.CommunityMemberStatusType, page, limit int, tx *gorm.DB) ([]tables.CommunityMember, error) {
	_, _, community, err := RequireCommunityPerm(c, tx, db_enums.CommunityPermManageMembers)
	if err != nil {
		return nil, err
	}
	if err := db_helpers.ExpireCommunityTempBans(community.ID, tx); err != nil {
		return nil, err
	}
	return db_helpers.ListCommunityMembersByStatus(community.ID, status, page, limit, tx)
}
