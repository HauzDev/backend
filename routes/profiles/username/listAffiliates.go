package profiles_username_route_group

import (
	"net/http"

	profiles_username_common "hauz.dev/api/routes/profiles/username/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/routes/shared"
)

// GET /profiles/:username/affiliates?page=0&limit=20
// Perfis filiados à organização de username. Para um perfil comum a lista é vazia.
func listAffiliates(c *gin.Context) {
	username := c.Param("username")
	if !extra.ValidateUsername(username) {
		shared.Fail(c, http.StatusNotFound, profiles_username_common.ProfileNotFound)
		return
	}
	page, limit := shared.Page(c)

	list := []tables.Profile{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		profile, err := db_helpers.GetProfileByUsername(username, tx)
		if err != nil || profile == nil || profile.ID == 0 {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
		org, err := db_helpers.GetOrganizationByProfile(*profile, tx)
		if err != nil || org == nil {
			return err
		}
		user, _ := db_helpers.GetAuthedUserFromContext(c, tx)
		if org.IsSuspended() {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
		var viewerID uint64
		if user != nil && user.ProfileID != nil {
			viewerID = *user.ProfileID
		}
		list, err = db_helpers.ListAffiliatedProfiles(org.ID, viewerID, page, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}
