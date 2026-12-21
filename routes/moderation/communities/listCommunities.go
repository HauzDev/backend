package moderation_communities_routes_group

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

// GET /moderation/communities?page=0&limit=20 (Admin; inclui privadas e suspensas)
func listCommunities(c *gin.Context) {
	page, limit := shared.Page(c)
	out := []gin.H{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin); err != nil {
			return err
		}
		communities, err := db_helpers.ListCommunitiesByName(page, limit, tx)
		if err != nil {
			return err
		}
		for _, m := range communities {
			out = append(out, gin.H{"name": m.Name, "description": m.Description, "visibility": m.Visibility, "suspended": m.IsSuspended(), "suspended_until": m.SuspendedUntil, "suspension_reason": m.SuspensionReason})
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
