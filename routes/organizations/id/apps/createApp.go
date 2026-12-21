package organizations_id_apps_routes_group

import (
	"net/http"
	"strings"

	apps_common "hauz.dev/api/routes/apps/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// POST /organizations/:id/apps {username, name, bio, public, permissions}
// Devolve o app e o token ("App [ID].[Segredo]"), que só aparece agora.
func createApp(c *gin.Context) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return
	}
	var body struct {
		Username string `json:"username"`
		Name     string `json:"name"`
		Bio      string `json:"bio"`
		Public   bool   `json:"public"`
		// Permissões de comunidade que o app pede ao ser instalado.
		Permissions db_enums.CommunityPerm `json:"permissions"`
	}
	if c.ShouldBindJSON(&body) != nil || !extra.ValidateUsername(body.Username) || len(body.Name) > 50 || len(body.Bio) > 700 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	var app *tables.App
	var token string
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, &orgID, db_enums.OrganizationRolePermManageApps, tx)
		if err != nil {
			return err
		}
		lc := strings.ToLower(body.Username)
		if !db_helpers.IsStaffAdmin(user) && extra.IsUsernameBlocked(body.Username) {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		if taken, err := db_helpers.ProfileUsernameTaken(lc, tx); err != nil {
			return err
		} else if taken {
			return shared.Err(http.StatusConflict, apps_common.UsernameTaken)
		}
		if reserved, err := db_helpers.UsernameReserved(lc, db_helpers.NameHolder{UserID: user.ID}, tx); err != nil {
			return err
		} else if reserved {
			return shared.Err(http.StatusConflict, apps_common.UsernameTaken)
		}
		app, token, err = db_helpers.CreateApp(actor.Organization, user.ID, body.Username, body.Name, body.Bio, body.Public, body.Permissions, tx)
		if err != nil {
			return err
		}
		return db_helpers.OrganizationAudit(tx, orgID, user.ID, db_enums.OrganizationAuditAppCreated, tables.AuditDetails{TargetProfileID: &app.ProfileID, TargetUsername: body.Username})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"app": app, "token": token})
}
