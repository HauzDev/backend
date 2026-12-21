package apps_id_routes_group

import (
	"net/http"

	apps_common "hauz.dev/api/routes/apps/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// DELETE /apps/:id (só o dono da organização)
func deleteApp(c *gin.Context) {
	appID, ok := shared.ParamID(c, "id", api_errors.InvalidApp)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}
		app, err := db_helpers.GetAppByID(appID, tx)
		if err != nil {
			return err
		}
		if app == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidApp)
		}
		owner, err := db_helpers.IsOrganizationOwner(app.OrganizationID, user.ID, tx)
		if err != nil {
			return err
		}
		if !owner {
			return shared.Err(http.StatusForbidden, apps_common.NotAppOwner)
		}
		if err := db_helpers.DeleteApp(app, tx); err != nil {
			return err
		}
		return db_helpers.OrganizationAudit(tx, app.OrganizationID, user.ID, db_enums.OrganizationAuditAppDeleted, tables.AuditDetails{TargetUsername: app.Profile.Username})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
