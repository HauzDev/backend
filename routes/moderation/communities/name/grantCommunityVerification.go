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

// PUT /moderation/communities/:name/verification {type, reason} (Admin)
func grantCommunityVerification(c *gin.Context) {
	var body struct {
		Type   db_enums.VerificationType `json:"type" binding:"required"`
		Reason string                    `json:"reason" binding:"required,max=500"`
	}
	if c.ShouldBindJSON(&body) != nil || body.Type == db_enums.VerificationNone || !body.Type.ValidForCommunity() {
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
		if err := db_helpers.SetCommunityVerification(community.ID, body.Type, tx); err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "community_verified", tables.AuditDetails{TargetCommunityID: &community.ID, Name: &community.Name, Verification: string(body.Type), Reason: body.Reason})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
