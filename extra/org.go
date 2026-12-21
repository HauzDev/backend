package extra

type OptionalOrg struct {
	OrganizationID *uint64 `json:"organization_id" form:"organization_id"`
}
