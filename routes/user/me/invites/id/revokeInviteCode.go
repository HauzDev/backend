package user_me_invites_id

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// DELETE /user/me/invites/:id/code
// Revoga o código. O convite continua com o dono, que pode gerar outro.
func revokeInviteCode(c *gin.Context) {
	id, ok := shared.ParamID(c, "id", inviteNotFound)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		invite, err := ownInvite(c, tx, id)
		if err != nil {
			return err
		}
		if db_helpers.DescribeInvite(*invite).Status != db_helpers.InvitePending {
			return shared.Err(http.StatusConflict, inviteNoCode)
		}
		return db_helpers.ClearInviteCode(invite, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
