package communities_name_apps_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// POST /communities/:name/apps/:id {organization_id?, permissions?}
// permissions é a soma das permissões pedidas ao app; só valem as que quem instala também tem. Se sobrar
// alguma, o app ganha um cargo protegido (que some quando ele sai).
func installApp(c *gin.Context) {
	appID, ok := shared.ParamID(c, "id", api_errors.InvalidApp)
	if !ok {
		return
	}
	var body struct {
		OrganizationID *uint64                 `json:"organization_id"`
		Permissions    *db_enums.CommunityPerm `json:"permissions"` // ausente: as que o app pede
	}
	if !shared.BindJSON(c, &body) {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}
		community, _, perms, err := managerContext(c.Param("name"), body.OrganizationID, user, tx)
		if err != nil {
			return err
		}
		if community.IsSuspended() {
			return shared.Err(http.StatusForbidden, api_errors.Suspended)
		}
		app, err := db_helpers.GetAppByID(appID, tx)
		if err != nil {
			return err
		}
		if app == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidApp)
		}
		if !db_helpers.UserCanInstallApp(user, app, tx) {
			// Não revela a existência de um app privado.
			return shared.Err(http.StatusNotFound, api_errors.InvalidApp)
		}
		wanted := app.RequestedPermissions
		if body.Permissions != nil {
			wanted = *body.Permissions
		}
		granted := wanted & perms
		// Administrador só vem de quem também é administrador (perms já reflete isso).
		return db_helpers.InstallApp(community, app, user.ID, granted, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
