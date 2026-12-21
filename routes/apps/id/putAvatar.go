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
	"hauz.dev/api/routes/shared"
)

// PUT /apps/:id/avatar: o corpo é o arquivo da imagem. Exige Gerenciar apps na organização.
func putAppAvatar(c *gin.Context) {
	user, _, err := apps_common.ManageApp(c, db.GetReadDB())
	if err != nil {
		apps_common.Fail(c, err)
		return
	}
	data, err := shared.ReadUpload(c, user.ID, shared.MaxAvatarBytes)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	row, err := shared.SaveImage(c, user.ID, db_helpers.MediaAvatar, data, func(key string, tx *gorm.DB) error {
		// Conferido de novo: a permissão pode ter mudado durante o envio.
		_, app, err := apps_common.ManageApp(c, tx)
		if err != nil {
			return err
		}
		if err := db_helpers.UpdateProfileFields(app.ProfileID, map[string]interface{}{"avatar": key}, tx); err != nil {
			return err
		}
		return db_helpers.OrganizationAudit(tx, app.OrganizationID, user.ID, db_enums.OrganizationAuditAppUpdated, tables.AuditDetails{TargetProfileID: &app.ProfileID, TargetUsername: app.Profile.Username})
	})
	if err != nil {
		apps_common.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"avatar": row.Key})
}
