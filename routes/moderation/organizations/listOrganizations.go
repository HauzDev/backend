package moderation_organizations_routes_group

import (
	"net/http"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// GET /moderation/organizations?page=0&limit=20 (Admin)
func listOrganizations(c *gin.Context) {
	page, limit := shared.Page(c)
	out := []gin.H{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin); err != nil {
			return err
		}
		orgs, err := db_helpers.ListOrganizationsWithProfile(page, limit, tx)
		if err != nil {
			return err
		}
		for _, o := range orgs {
			out = append(out, gin.H{"id": o.ID, "profile": o.Profile, "suspended": o.IsSuspended(), "suspended_until": o.SuspendedUntil, "suspension_reason": o.SuspensionReason})
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
