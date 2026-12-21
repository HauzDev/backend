package organizations_id_roles_role_id_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	orgaccess "hauz.dev/api/routes/organizations/id/access"
	"hauz.dev/api/routes/shared"
)

// PUT /organizations/:id/roles/:role_id/access (mesmo corpo do acesso por membro)
func setRoleAccess(c *gin.Context) {
	var body orgaccess.Body
	if c.ShouldBindJSON(&body) != nil || !body.Valid() {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, orgID, roleID, err := roleAccessTarget(c, tx)
		if err != nil || user == nil {
			return err
		}
		return orgaccess.Apply(tx, user, orgID, tables.OrgAccessSubjectRole, roleID, body)
	})
	if c.Writer.Written() {
		return
	}
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
