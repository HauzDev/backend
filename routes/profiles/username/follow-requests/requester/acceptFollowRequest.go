package profiles_username_follow_requests_requester_route_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	profiles_username_common "hauz.dev/api/routes/profiles/username/common"
	"hauz.dev/api/routes/shared"
)

// POST /profiles/:username/follow-requests/:requester/accept
// :username precisa ser o perfil de quem age (o próprio ou o da organização).
func acceptFollowRequest(c *gin.Context) {
	var body extra.OptionalOrg
	if !shared.BindJSON(c, &body) {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		target, requester, err := pendingRequest(c, body.OrganizationID, tx)
		if err != nil {
			return err
		}
		affected, err := db_helpers.ResolveFollowRequest(requester.ID, target.ID, true, tx)
		if err != nil {
			return err
		}
		if affected == 0 {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
		db_helpers.TryNotify(requester.ID, db_enums.NotificationFollowAccepted, &target.ID, nil, tables.NotificationDetails{}, tx)
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "accepted"})
}
