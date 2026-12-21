package moderation_communities_name_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// DELETE /moderation/communities/:name/verification {reason} (Admin)
func revokeCommunityVerification(c *gin.Context) {
	var body guard.ReasonBody
	if c.ShouldBindJSON(&body) != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin)
		if err != nil {
			return err
		}
		community, err := guard.CommunityTarget(c, tx)
		if err != nil {
			return err
		}
		v := db_enums.VerificationNone
		if err := db_helpers.SetCommunityVerification(community.ID, v, tx); err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "community_unverified", tables.AuditDetails{TargetCommunityID: &community.ID, Name: &community.Name, Verification: string(v), Reason: body.Reason})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
