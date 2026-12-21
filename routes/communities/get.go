package communities_routes_group

import (
	"net/http"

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

// GET /communities
func getMyCommunities(c *gin.Context) {
	var query extra.OptionalOrg
	if err := c.ShouldBindQuery(&query); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var communities *[]tables.Community
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, query.OrganizationID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}

		communities, err = db_helpers.GetProfileCommunities(actor.Profile, tx)
		if err != nil || communities == nil {
			return err
		}
		if err := db_helpers.MarkUnreadCommunities(actor.Profile, *communities, tx); err != nil {
			return err
		}
		if query.OrganizationID == nil {
			return nil
		}
		access, err := db_helpers.GetOrgAccess(*query.OrganizationID, user.ID, tx)
		if err != nil || !access.Communities.Restricted() {
			return err
		}
		visible := []tables.Community{}
		for _, community := range *communities {
			if access.Communities.Can(community.ID) {
				visible = append(visible, community)
			}
		}
		communities = &visible
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, communities)
}
