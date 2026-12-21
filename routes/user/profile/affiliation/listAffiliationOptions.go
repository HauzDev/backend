package user_profile_affiliation

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared"
)

// GET /user/profile/affiliation/options?page=0&limit=20&organization_id=
// Organizações às quais você pode se filiar.
func listAffiliationOptions(c *gin.Context) {
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	page, limit := shared.Page(c)

	type option struct {
		OrganizationID uint64         `json:"organization_id"`
		Profile        tables.Profile `json:"profile"`
		Current        bool           `json:"current"`
	}
	out := []option{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		_, profile, err := affiliationActor(c, orgID, tx)
		if err != nil {
			return err
		}
		orgs, err := db_helpers.ListAffiliationOptions(profile.ID, page, limit, tx)
		if err != nil {
			return err
		}
		for _, org := range orgs {
			current := profile.AffiliatedBy != nil && profile.AffiliatedOrganizationID != nil && *profile.AffiliatedOrganizationID == org.ID
			out = append(out, option{OrganizationID: org.ID, Profile: org.Profile, Current: current})
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
