package communities_routes_group

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

type moveBody struct {
	extra.OptionalOrg
	Community string `json:"community" binding:"required"`
	Before    string `json:"before"`
	After     string `json:"after"`
}

// PATCH /communities
// Move uma comunidade da lista para antes ou depois de outra.
func moveMyCommunity(c *gin.Context) {
	var body moveBody
	if err := c.ShouldBindJSON(&body); err != nil || (body.Before == "") == (body.After == "") {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}
		communities, err := db_helpers.GetProfileCommunities(actor.Profile, tx)
		if err != nil {
			return err
		}
		var access *db_helpers.OrgAccess
		if body.OrganizationID != nil {
			access, err = db_helpers.GetOrgAccess(*body.OrganizationID, user.ID, tx)
			if err != nil {
				return err
			}
		}

		// Só entram as comunidades que aparecem em GET /communities para quem pede.
		order := make([]uint64, len(*communities))
		byName := map[string]int{}
		for i, community := range *communities {
			order[i] = community.ID
			if access == nil || access.Communities.Can(community.ID) {
				byName[community.LcName] = i
			}
		}
		moved, okMoved := byName[strings.ToLower(strings.TrimSpace(body.Community))]
		target, okTarget := byName[strings.ToLower(strings.TrimSpace(body.Before+body.After))]
		if !okMoved || !okTarget {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		if moved == target {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		movedID, targetID := order[moved], order[target]
		order = slices.Delete(order, moved, moved+1)
		at := slices.Index(order, targetID)
		if body.After != "" {
			at++
		}
		order = slices.Insert(order, at, movedID)

		for position, id := range order {
			if err := db_helpers.SetCommunityPosition(id, actor.Profile.ID, position, tx); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
