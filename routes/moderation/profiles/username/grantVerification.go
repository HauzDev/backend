package moderation_profiles_username_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// PUT /moderation/profiles/:username/verification {type, reason} (Admin)
func grantVerification(c *gin.Context) {
	var body struct {
		Type   db_enums.VerificationType `json:"type" binding:"required"`
		Reason string                    `json:"reason" binding:"required,max=500"`
	}
	// Tirar o selo é DELETE, nunca PUT com NONE.
	if c.ShouldBindJSON(&body) != nil || body.Type == db_enums.VerificationNone {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin)
		if err != nil {
			return err
		}
		profile, isOrg, err := guard.VerificationProfile(c, tx)
		if err != nil {
			return err
		}
		if !body.Type.ValidFor(isOrg) {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		return guard.ApplyProfileVerification(tx, actor.ID, profile, body.Type, body.Reason)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
