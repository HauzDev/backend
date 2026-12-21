package user_profile_route_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared"
)

// PUT /user/profile/avatar: o corpo é o arquivo da imagem.
func putAvatar(c *gin.Context) {
	user, _, err := shared.ImageActor(c, db_enums.OrganizationRolePermProfileEdit, db.GetReadDB())
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	data, err := shared.ReadUpload(c, user.ID, shared.MaxAvatarBytes)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	row, err := shared.SaveImage(c, user.ID, db_helpers.MediaAvatar, data, func(key string, tx *gorm.DB) error {
		// Conferido de novo: a permissão pode ter mudado durante o envio.
		_, actor, err := shared.ImageActor(c, db_enums.OrganizationRolePermProfileEdit, tx)
		if err != nil {
			return err
		}
		if err := db_helpers.UpdateProfileFields(actor.Profile.ID, map[string]interface{}{"avatar": key}, tx); err != nil {
			return err
		}
		if actor.Organization == nil {
			return nil
		}
		return db_helpers.OrganizationAudit(tx, actor.Organization.ID, user.ID, db_enums.OrganizationAuditProfileUpdated, _db.AuditDetails{})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"avatar": row.Key})
}
