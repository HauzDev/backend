package user_me_invites_id

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/routes/shared"
)

// POST /user/me/invites/:id/code
// Gera o código do convite (201). Se já houver um válido, devolve o mesmo (200).
func createInviteCode(c *gin.Context) {
	id, ok := shared.ParamID(c, "id", inviteNotFound)
	if !ok {
		return
	}
	var info db_helpers.InviteInfo
	status := http.StatusOK
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		invite, err := ownInvite(c, tx, id)
		if err != nil {
			return err
		}
		if info = db_helpers.DescribeInvite(*invite); info.Status == db_helpers.InvitePending {
			return nil
		}
		code, err := extra.GenString(20)
		if err != nil {
			return err
		}
		expires := time.Now().Add(tables.InviteCodeTTL)
		if err := db_helpers.SetInviteCode(invite, code, expires, tx); err != nil {
			return err
		}
		invite.Code, invite.CodeExpiresAt = code, &expires
		info, status = db_helpers.DescribeInvite(*invite), http.StatusCreated
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(status, info)
}
