package communities_name_members_username_routes_group

import (
	"hauz.dev/api/extra"
)

type memberRoleBody struct {
	extra.OptionalOrg
	RoleID uint64 `json:"role_id" binding:"required,gt=0"`
}
