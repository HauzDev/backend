package organizations_id_members_id_user_id_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// GET /organizations/:id/members/id/:user_id/communities
func getCommunitiesAccess(c *gin.Context) {
	resp := communitiesAccess{Communities: []string{}}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		_, target, err := accessTarget(c, tx, false)
		if err != nil || target == nil {
			return err
		}
		resp.Restricted = target.CommunitiesRestricted
		resp.Communities, err = db_helpers.ListMemberCommunityNames(target.OrganizationID, target.UserID, tx)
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
