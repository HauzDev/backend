package profiles_username_following_route_group

import (
	"net/http"

	profiles_username_common "hauz.dev/api/routes/profiles/username/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /profiles/:username/following/:other?organization_id=
// Relação entre dois perfis quaisquer. Só mostra seguimentos aceitos e respeita perfis privados
// e a opção hide_follow_relations dos dois perfis.
func getRelationBetween(c *gin.Context) {
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	nameA, nameB := c.Param("username"), c.Param("other")

	var resp gin.H
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}

		a, err := db_helpers.GetProfileByUsername(nameA, tx)
		if err != nil {
			return err
		}
		b, err := db_helpers.GetProfileByUsername(nameB, tx)
		if err != nil {
			return err
		}
		if a == nil || b == nil {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
		if a.ID == b.ID {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		for _, p := range []*tables.Profile{a, b} {
			if p.ID == actor.Profile.ID {
				continue
			}
			visible, err := db_helpers.CanSeeProfileContent(p, actor.Profile.ID, tx)
			if err != nil {
				return err
			}
			staff, err := db_helpers.IsStaffProfile(actor.Profile.ID, tx)
			if err != nil {
				return err
			}
			if !visible || (p.HideFollowRelations && !staff) {
				return shared.Err(http.StatusForbidden, profiles_username_common.RelationHidden)
			}
		}

		aFollowsB, err := db_helpers.IsFollowing(a.ID, b.ID, tx)
		if err != nil {
			return err
		}
		bFollowsA, err := db_helpers.IsFollowing(b.ID, a.ID, tx)
		if err != nil {
			return err
		}
		best, err := db_helpers.AreBestFriends(a.ID, b.ID, tx)
		if err != nil {
			return err
		}
		resp = gin.H{
			"follows":      aFollowsB, // :username segue :other
			"followed_by":  bFollowsA, // :other segue :username
			"friends":      aFollowsB && bFollowsA,
			"best_friends": best,
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}
