package moderation_users_routes_group

import (
	"net/http"
	"strings"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// GET /moderation/users?q=&role=&banned=&page=0&limit=20 (Admin): busca por username ou e-mail.
func list(c *gin.Context) {
	page, limit := shared.Page(c)
	out := []gin.H{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin); err != nil {
			return err
		}
		f := db_helpers.UserRowFilter{Search: c.Query("q"), Banned: c.Query("banned") == "true"}
		if r := strings.ToUpper(c.Query("role")); r != "" {
			for n, label := range guard.RoleLabels {
				if label == r {
					n := n
					f.Role = &n
				}
			}
		}
		rows, err := db_helpers.ListUserRows(f, page, limit, tx)
		if err != nil {
			return err
		}
		for _, r := range rows {
			out = append(out, guard.UserRowJSON(r))
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
