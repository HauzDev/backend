package communities_name_routes_group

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

// POST /communities/:name/join
func joinCommunity(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var body extra.OptionalOrg
	if !extra.ValidateCommunityName(name) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	if !shared.BindJSON(c, &body) {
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

		community, err := db_helpers.GetCommunityByName(name, tx)
		if err != nil {
			return err
		}
		if community == nil || community.ID == 0 {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		if community.IsSuspended() {
			staff, err := db_helpers.IsStaffProfile(actor.Profile.ID, tx)
			if err != nil {
				return err
			}
			if !staff {
				return shared.Err(http.StatusForbidden, api_errors.Suspended)
			}
		}
		member, err := db_helpers.GetCommunityMemberByProfile(community, actor.Profile, tx)
		if err != nil {
			return err
		}
		if member != nil && member.Status == db_enums.CommunityMemberStatusTypeBanned {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}

		if err := db_helpers.JoinCommunity(community, actor.Profile, tx); err != nil {
			return err
		}
		joined, err := db_helpers.GetCommunityMemberByProfile(community, actor.Profile, tx)
		if err != nil {
			return err
		}
		// Repetir o pedido não avisa de novo.
		if joined != nil && (member == nil || member.Status != joined.Status) {
			action := "joined"
			if joined.Status == db_enums.CommunityMemberStatusTypePending {
				action = "requested"
			}
			db_helpers.TryNotify(community.OwnerID, db_enums.NotificationCommunityMember, &actor.Profile.ID, nil, tables.NotificationDetails{CommunityName: community.Name, Action: action}, tx)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
