// Package apps_common reúne o que as rotas de apps (em qualquer pasta) compartilham.
package apps_common

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// ManageApp confere o login, carrega o app do caminho e exige o gerenciamento de apps na organização dele.
func ManageApp(c *gin.Context, tx *gorm.DB) (*tables.User, *tables.App, error) {
	appID, ok := shared.ParamID(c, "id", api_errors.InvalidApp)
	if !ok {
		return nil, nil, ErrAlreadyAnswered
	}
	user, err := shared.AuthUser(c, tx)
	if err != nil {
		return nil, nil, err
	}
	return ManageAppOf(user.ID, appID, db_enums.OrganizationRolePermManageApps, tx)
}

// ManageAppOf é o mesmo conferimento com a permissão pedida, usado também na ação já confirmada (segundo fator).
func ManageAppOf(userID, appID uint64, perm db_enums.OrganizationRolePerm, tx *gorm.DB) (*tables.User, *tables.App, error) {
	user, err := db_helpers.GetUserByID(userID, tx)
	if err != nil {
		return nil, nil, err
	}
	if user == nil {
		return nil, nil, shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
	}
	app, err := db_helpers.GetAppByID(appID, tx)
	if err != nil {
		return nil, nil, err
	}
	if app == nil {
		return nil, nil, shared.Err(http.StatusNotFound, api_errors.InvalidApp)
	}
	if _, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, &app.OrganizationID, perm, tx); err != nil {
		return nil, nil, err
	}
	return user, app, nil
}

type AnsweredErr struct{}

func (AnsweredErr) Error() string { return "resposta já enviada" }

var ErrAlreadyAnswered error = AnsweredErr{}

// Fail responde o erro, a menos que a resposta já tenha sido enviada.
func Fail(c *gin.Context, err error) {
	if _, ok := err.(AnsweredErr); ok || c.Writer.Written() {
		return
	}
	shared.FailErr(c, err)
}

// VisibleApp diz se quem pede pode instalar o app e esconde (404) app privado de quem não pode.
func VisibleApp(c *gin.Context, app *tables.App, tx *gorm.DB) (bool, error) {
	if app == nil {
		return false, shared.Err(http.StatusNotFound, api_errors.InvalidApp)
	}
	canInstall := false
	if user, _ := db_helpers.GetAuthedUserFromContext(c, tx); user != nil && user.ID != 0 && !user.IsApp {
		canInstall = db_helpers.UserCanInstallApp(user, app, tx)
	}
	if !app.Public && !canInstall {
		return false, shared.Err(http.StatusNotFound, api_errors.InvalidApp)
	}
	return canInstall, db_helpers.FillAppDetails(app, false, tx)
}

const (
	UsernameTaken = 1001
	NotAppOwner   = 1002
)
