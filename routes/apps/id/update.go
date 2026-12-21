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

// PATCH /apps/:id {public?, name?, bio?, permissions?}
func updateApp(c *gin.Context) {
	var body struct {
		Public      *bool                   `json:"public"`
		Name        *string                 `json:"name"`
		Bio         *string                 `json:"bio"`
		Permissions *db_enums.CommunityPerm `json:"permissions"`
	}
	if c.ShouldBindJSON(&body) != nil || (body.Name != nil && len(*body.Name) > 50) || (body.Bio != nil && len(*body.Bio) > 700) ||
		(body.Public == nil && body.Name == nil && body.Bio == nil && body.Permissions == nil) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, app, err := apps_common.ManageApp(c, tx)
		if err != nil {
			return err
		}
		if err := db_helpers.UpdateApp(app, body.Public, body.Name, body.Bio, body.Permissions, tx); err != nil {
			return err
		}
		return db_helpers.OrganizationAudit(tx, app.OrganizationID, user.ID, db_enums.OrganizationAuditAppUpdated, tables.AuditDetails{TargetProfileID: &app.ProfileID, TargetUsername: app.Profile.Username})
	})
	if err != nil {
		apps_common.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
