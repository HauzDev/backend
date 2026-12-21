package organizations_id_apps_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /organizations/:id/apps?page=&limit= (quem gerencia apps na organização)
func listOrganizationApps(c *gin.Context) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return
	}
	page, limit := shared.Page(c)
	var apps []tables.App
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}
		if _, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, &orgID, db_enums.OrganizationRolePermManageApps, tx); err != nil {
			return err
		}
		apps, err = db_helpers.ListOrganizationApps(orgID, page, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, apps)
}
