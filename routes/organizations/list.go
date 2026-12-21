package organizations_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// listedOrganization expõe o id (para agir como a organização) e o que o usuário pode fazer nela.
type listedOrganization struct {
	tables.Organization
	ID          uint64 `json:"id"`
	Permissions uint64 `json:"permissions"`
}

// GET /organizations (organizações em que o usuário é membro)
func list(c *gin.Context) {
	orgs := []listedOrganization{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}

		members, err := db_helpers.ListAcceptedOrganizationMemberships(user.ID, tx)
		if err != nil {
			return err
		}
		for _, m := range members {
			roles, err := db_helpers.GetOrganizationMemberRoles(&m, tx)
			if err != nil {
				return err
			}
			orgs = append(orgs, listedOrganization{
				Organization: m.Organization,
				ID:           m.Organization.ID,
				Permissions:  db_helpers.GetUserOrganizationPermsByRoles(roles),
			})
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, orgs)
}
