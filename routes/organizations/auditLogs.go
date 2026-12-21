package organizations_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /organizations/audit-logs?organization_id=
func auditLogs(c *gin.Context) {
	orgIDp, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	if orgIDp == nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	orgID := *orgIDp

	page, limit := shared.Page(c)
	var logs []tables.OrganizationAuditLog
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}

		org, err := db_helpers.GetOrganizationByID(orgID, tx)
		if err != nil {
			return err
		}
		if org == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidOrganization)
		}
		member, err := db_helpers.GetOrganizationMemberByUserAndOrganization(user, org, tx)
		if err != nil {
			return err
		}
		if member == nil || member.Status != "accepted" {
			return shared.Err(http.StatusForbidden, api_errors.InvalidOrganization)
		}
		if !db_helpers.UserHaveOrganizationPerm(user, org, db_enums.OrganizationRolePermAuditLogView, tx) {
			return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
		}

		if err := func() (err error) { logs, err = db_helpers.ListOrganizationAuditLogs(org.ID, page, limit, tx); return }(); err != nil {
			return err
		}
		for i := range logs {
			logs[i].AuthorProfile = logs[i].Author.Profile
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, logs)
}
