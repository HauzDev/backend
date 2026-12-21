package organizations_roles_common

type RoleRequest struct {
	Name        string  `json:"name"`
	Position    *uint8  `json:"position"`
	Permissions *uint64 `json:"permissions"`
	Color       *uint32 `json:"color"`
}
