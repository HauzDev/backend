package organizations_routes_group

type createRequest struct {
	Username string `json:"username" binding:"required"`
	Name     string `json:"name"`
	Bio      string `json:"bio"`
	Pronouns string `json:"pronouns"`
}
