package communities_name_mod_requests_username_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	communities_mod_common "hauz.dev/api/routes/communities/name/mod/common"
	"hauz.dev/api/routes/shared"
)

// POST /communities/:name/mod/requests/:username/approve
func approveRequest(c *gin.Context) {
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, community, target, err := communities_mod_common.PendingRequest(c, db_enums.CommunityMemberStatusTypeActive, tx)
		if err != nil {
			return err
		}
		db_helpers.TryNotify(target.ID, db_enums.NotificationCommunityRequest, nil, nil, tables.NotificationDetails{CommunityName: community.Name, Status: "APPROVED"}, tx)
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, communities_mod_common.AuditRequestApproved, tables.AuditDetails{TargetProfileID: &target.ID, TargetUsername: target.Username})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
