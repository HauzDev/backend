package communities_name_roles_routes_group

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /communities/:name/roles (login opcional)
func listRoles(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var query extra.OptionalOrg
	if c.ShouldBindQuery(&query) != nil || !extra.ValidateCommunityName(name) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var roles interface{}
	denied := false
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		var profile *tables.Profile
		if user != nil && user.ID != 0 {
			actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, query.OrganizationID, db_enums.OrganizationRolePerm(0), tx)
			if err != nil {
				return err
			}
			profile = actor.Profile
		}

		community, err := db_helpers.GetCommunityByName(name, tx)
		if err != nil {
			return err
		}
		if community == nil || community.ID == 0 {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		canAccess, err := db_helpers.CanProfileAccessCommunityMetadata(community, profile, tx)
		if err != nil {
			return err
		}
		if !canAccess {
			denied = true
			return nil
		}

		roles, err = db_helpers.ListCommunityRoles(community, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	if denied {
		c.JSON(http.StatusForbidden, []string{})
		return
	}
	c.JSON(http.StatusOK, roles)
}
