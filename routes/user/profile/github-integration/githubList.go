package user_profile_github_integration

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /v1/user/profile/github-integration?organization_id=
func listGithubIntegrations(c *gin.Context) {
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}

	out := []gin.H{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePermPost, tx)
		if err != nil {
			return err
		}

		list, err := db_helpers.ListGithubIntegrations(actor.Profile.ID, tx)
		if err != nil {
			return err
		}
		for _, g := range list {
			out = append(out, gin.H{"id": g.ID, "repository": g.Repository, "created_at": g.CreatedAt, "webhook_url": fmt.Sprintf("/api/v1/user/profile/github-integration/%d", g.ID)})
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
