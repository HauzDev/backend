package user_me_invites

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// GET /user/me/invites?page=0&limit=20
func listInvites(c *gin.Context) {
	page, limit := shared.Page(c)
	out := []db_helpers.InviteInfo{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}
		out, err = db_helpers.ListInvites(user.ID, page, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
