package moderation_users_username_routes_group

import (
	"net/http"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// PUT /moderation/users/:username/role {role: MEMBER|MODERATOR|ADMIN} (admins; só abaixo do próprio cargo)
func setRole(c *gin.Context) {
	var body struct {
		Role string `json:"role"`
	}
	if c.ShouldBindJSON(&body) != nil || guard.RoleNames[body.Role] == 0 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin)
		if err != nil {
			return err
		}
		target, profile, err := guard.TargetUser(actor, c.Param("username"), tx)
		if err != nil {
			return err
		}
		if uint64(guard.RoleNames[body.Role]) >= actor.Role {
			return shared.Err(http.StatusForbidden, guard.AboveYou)
		}
		if err := db_helpers.SetUserRole(target.ID, uint64(guard.RoleNames[body.Role]), tx); err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "role_changed", tables.AuditDetails{TargetUserID: &target.ID, TargetUsername: profile.Username, PlatformRole: body.Role})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
