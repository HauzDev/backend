package organizations_id_members_id_user_id_routes_group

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

// PUT /organizations/:id/members/id/:user_id/access {communities: {mode, names}, channels: {mode, ids}}
// mode: "all" (padrão, tudo visível), "allow" (só os listados) ou "block" (todos menos os listados).
func setAccess(c *gin.Context) {
	var body orgaccess.Body
	if c.ShouldBindJSON(&body) != nil || !body.Valid() {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, target, err := accessTarget(c, tx, true)
		if err != nil || target == nil {
			return err
		}
		return orgaccess.Apply(tx, user, target.OrganizationID, tables.OrgAccessSubjectMember, target.UserID, body)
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
