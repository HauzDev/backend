package profiles_username_route_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/routes/shared"
)

// POST /profiles/:username/block
// Desfaz o seguimento nos dois sentidos. Enquanto bloqueado, um não vê as postagens do outro.
func blockProfile(c *gin.Context) {
	var body extra.OptionalOrg
	if !shared.BindJSON(c, &body) {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, target, err := blockTarget(c, body.OrganizationID, tx)
		if err != nil {
			return err
		}
		if err := db_helpers.CreateProfileBlock(actor.ID, target.ID, tx); err != nil {
			return err
		}
		return db_helpers.DeleteFollowBetween(actor.ID, target.ID, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
