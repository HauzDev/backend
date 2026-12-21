package organizations_id_roles_role_id_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	tables "hauz.dev/api/db/tables"
	orgaccess "hauz.dev/api/routes/organizations/id/access"
	"hauz.dev/api/routes/shared"
)

// GET /organizations/:id/roles/:role_id/access
func getRoleAccess(c *gin.Context) {
	var resp *orgaccess.Response
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, orgID, roleID, err := roleAccessTarget(c, tx)
		if err != nil || user == nil {
			return err
		}
		resp, err = orgaccess.Read(tx, orgID, tables.OrgAccessSubjectRole, roleID)
		return err
	})
	if c.Writer.Written() {
		return
	}
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}
