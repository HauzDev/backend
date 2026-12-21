package communities_name_apps_routes_group

import (
	"net/http"
	"strings"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// managerContext confere o login, a comunidade e as permissões de quem age. perms são as permissões efetivas
// (Admin concede todas); falha com 403 sem "Gerenciar apps".
func managerContext(name string, orgID *uint64, user *tables.User, tx *gorm.DB) (*tables.Community, *tables.Profile, db_enums.CommunityPerm, error) {
	name = strings.TrimSpace(name)
	if !extra.ValidateCommunityName(name) {
		return nil, nil, 0, shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
	}
	actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePerm(0), tx)
	if err != nil {
		return nil, nil, 0, err
	}
	community, err := db_helpers.GetCommunityByName(name, tx)
	if err != nil {
		return nil, nil, 0, err
	}
	if community == nil || community.ID == 0 {
		return nil, nil, 0, shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
	}
	roles, err := db_helpers.GetProfileCommunityRoles(actor.Profile, community, tx)
	if err != nil {
		return nil, nil, 0, err
	}
	perms := db_helpers.GetProfileCommunityPermsByRoles(roles)
	if perms&db_enums.CommunityPermAdmin != 0 {
		perms = ^db_enums.CommunityPerm(0)
	}
	if !db_helpers.ProfileHasPermissionCommunity(perms, db_enums.CommunityPermManageApps) {
		return nil, nil, 0, shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
	}
	return community, actor.Profile, perms, nil
}
