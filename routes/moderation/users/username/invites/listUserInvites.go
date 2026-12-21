package moderation_users_username_invites_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// GET /moderation/users/:username/invites?page=0&limit=20 (Admin). Sem os códigos.
func listUserInvites(c *gin.Context) {
	page, limit := shared.Page(c)
	out := []db_helpers.InviteInfo{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin); err != nil {
			return err
		}
		user, _, err := guard.InviteOwner(c, tx)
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
	for i := range out {
		out[i].Code = ""
	}
	c.JSON(http.StatusOK, out)
}
