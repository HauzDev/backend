package organizations_id_members_username_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	organizations_members_common "hauz.dev/api/routes/organizations/id/members/common"
	"hauz.dev/api/routes/shared"
)

// POST /organizations/:id/members/:username/invite (o mesmo convite, achando a conta pelo username)
func inviteByUsername(c *gin.Context) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		// Conta inexistente cai na mesma resposta de um ID inexistente, depois de conferir a sessão.
		var targetID uint64
		profile, err := db_helpers.GetProfileByUsername(c.Param("username"), tx)
		if err != nil {
			return err
		}
		if profile != nil {
			target, err := db_helpers.GetUserByProfile(*profile, tx)
			if err != nil {
				return err
			}
			if target != nil {
				targetID = target.ID
			}
		}
		user, org, err := organizations_members_common.InviteContext(c, orgID, targetID, tx)
		if err != nil {
			return err
		}
		return organizations_members_common.InviteMember(user, org, targetID, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
