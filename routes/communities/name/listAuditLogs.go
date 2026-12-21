package communities_name_routes_group

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /communities/:name/audit-logs
func listAuditLogs(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	page, err := strconv.ParseUint(c.DefaultQuery("page", "0"), 10, 32)
	limit, limitErr := strconv.ParseUint(c.DefaultQuery("limit", "50"), 10, 32)
	if !extra.ValidateCommunityName(name) || err != nil || limitErr != nil || limit < 1 || limit > shared.MaxPageSize {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var logs []tables.CommunityAuditLog
	err = db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		profile, err := db_helpers.GetProfileByUser(user, tx)
		if err != nil {
			return err
		}
		if profile == nil {
			return shared.Err(http.StatusForbidden, api_errors.NeedsProfile)
		}

		community, err := db_helpers.GetCommunityByName(name, tx)
		if err != nil {
			return err
		}
		if community == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		roles, err := db_helpers.GetProfileCommunityRoles(profile, community, tx)
		if err != nil {
			return err
		}
		if !db_helpers.ProfileHasPermissionCommunity(db_helpers.GetProfileCommunityPermsByRoles(roles), db_enums.CommunityPermAuditView) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}

		logs, err = db_helpers.ListCommunityAuditLogs(community.ID, int(page), int(limit), tx)
		if err != nil {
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
