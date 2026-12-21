package profiles_username_follow_requests_requester_route_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	profiles_username_common "hauz.dev/api/routes/profiles/username/common"
	"hauz.dev/api/routes/shared"
)

// DELETE /profiles/:username/follow-requests/:requester
func rejectFollowRequest(c *gin.Context) {
	var body extra.OptionalOrg
	if !shared.BindJSON(c, &body) {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		target, requester, err := pendingRequest(c, body.OrganizationID, tx)
		if err != nil {
			return err
		}
		affected, err := db_helpers.ResolveFollowRequest(requester.ID, target.ID, false, tx)
		if err != nil {
			return err
		}
		if affected == 0 {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
