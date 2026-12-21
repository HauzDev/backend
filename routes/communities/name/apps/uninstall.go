package communities_name_apps_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// DELETE /communities/:name/apps/:id?organization_id=
func uninstallApp(c *gin.Context) {
	appID, ok := shared.ParamID(c, "id", api_errors.InvalidApp)
	if !ok {
		return
	}
	var query extra.OptionalOrg
	if c.ShouldBindQuery(&query) != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}
		community, _, _, err := managerContext(c.Param("name"), query.OrganizationID, user, tx)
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
		if in, err := db_helpers.GetCommunityApp(community.ID, app.ID, tx); err != nil {
			return err
		} else if in == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidApp)
		}
		return db_helpers.UninstallApp(community, app, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
