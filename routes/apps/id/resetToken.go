package apps_id_routes_group

import (
	"encoding/json"
	"net/http"

	apps_common "hauz.dev/api/routes/apps/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

const actionAppTokenReset = "apps.reset_token" // payload: resetTokenPayload

type resetTokenPayload struct {
	UserID uint64 `json:"user_id"`
	AppID  uint64 `json:"app_id"`
}

// POST /apps/:id/token
// Exige o segundo fator (erro 3), se a conta tiver OTP ou passkey. Gera um novo token e invalida o anterior;
// os sockets abertos com o token antigo são encerrados. O novo token só aparece na resposta final.
func resetToken(c *gin.Context) {
	var user *tables.User
	var app *tables.App
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		var err error
		user, app, err = apps_common.ManageApp(c, tx)
		if err != nil {
			return err
		}
		// Só quem tem Resetar token de app (ou Administrador) na organização.
		_, _, err = apps_common.ManageAppOf(user.ID, app.ID, db_enums.OrganizationRolePermResetAppTokens, tx)
		return err
	})
	if err != nil {
		apps_common.Fail(c, err)
		return
	}
	shared.WithSecondFactor(c, user, true, db.GetWriteDB(), actionAppTokenReset, resetTokenPayload{UserID: user.ID, AppID: app.ID})
}

func init() {
	pending.Register(actionAppTokenReset, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p resetTokenPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		var token string
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			user, app, err := apps_common.ManageAppOf(p.UserID, p.AppID, db_enums.OrganizationRolePermResetAppTokens, tx)
			if err != nil {
				return err
			}
			token, err = db_helpers.RotateAppToken(app, tx)
			if err != nil {
				return err
			}
			return db_helpers.OrganizationAudit(tx, app.OrganizationID, user.ID, db_enums.OrganizationAuditAppTokenReset, tables.AuditDetails{TargetProfileID: &app.ProfileID, TargetUsername: app.Profile.Username})
		})
		if err != nil {
			apps_common.Fail(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"token": token})
	})
}
