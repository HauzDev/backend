package organizations_id_members_id_user_id_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	tables "hauz.dev/api/db/tables"
	orgaccess "hauz.dev/api/routes/organizations/id/access"
	"hauz.dev/api/routes/shared"
)

// GET /organizations/:id/members/id/:user_id/access
func getAccess(c *gin.Context) {
	var resp *orgaccess.Response
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		_, target, err := accessTarget(c, tx, false)
		if err != nil || target == nil {
			return err
		}
		resp, err = orgaccess.Read(tx, target.OrganizationID, tables.OrgAccessSubjectMember, target.UserID)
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
