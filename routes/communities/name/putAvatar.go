package communities_name_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared"
)

// PUT /communities/:name/avatar: o corpo é o arquivo da imagem. Exige Gerenciar comunidade.
func putCommunityAvatar(c *gin.Context) {
	user, _, err := shared.ImageCommunity(c, db.GetReadDB())
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	data, err := shared.ReadUpload(c, user.ID, shared.MaxAvatarBytes)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	row, err := shared.SaveImage(c, user.ID, db_helpers.MediaCommunityAvatar, data, func(key string, tx *gorm.DB) error {
		// Conferido de novo: a permissão pode ter mudado durante o envio.
		_, community, err := shared.ImageCommunity(c, tx)
		if err != nil {
			return err
		}
		if err := db_helpers.SetCommunityImage(community.ID, "avatar", key, tx); err != nil {
			return err
		}
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, db_enums.CommunityAuditUpdated, tables.AuditDetails{})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"avatar": row.Key})
}
