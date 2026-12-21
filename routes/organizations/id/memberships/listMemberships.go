package organizations_id_memberships_routes_group

import (
	"net/http"

	organizations_id_common "hauz.dev/api/routes/organizations/id/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /organizations/:id/memberships?page=0&limit=20
// Organizações das quais :id é membro ou foi convidada (permissão Gerenciar membros).
func listMemberships(c *gin.Context) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return
	}
	page, limit := shared.Page(c)

	var list []db_helpers.OrgMembershipItem
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		_, org, err := organizations_id_common.OrganizationActor(c, orgID, db_enums.OrganizationRolePermManageMembers, tx)
		if err != nil {
			return err
		}
		list, err = db_helpers.ListOrganizationMemberships(org.ID, page, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}
