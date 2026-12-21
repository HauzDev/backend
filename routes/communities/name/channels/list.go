package communities_name_channels_routes_group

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

// GET /communities/:name/channels (login opcional)
func listChannels(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var query extra.OptionalOrg
	if c.ShouldBindQuery(&query) != nil || !extra.ValidateCommunityName(name) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var channels []*tables.CommunityChannel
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
		var member *tables.CommunityMember
		if profile != nil {
			member, err = db_helpers.ViewerMember(community, profile, tx)
			if err != nil {
				return err
			}
		}

		channels, err = db_helpers.ListCommunityChannels(community, member, tx)
		if err != nil {
			return err
		}
		if profile != nil {
			if err := db_helpers.MarkUnreadChannels(profile.ID, channels, tx); err != nil {
				return err
			}
		}
		// Agindo por uma organização, esconde os canais que a lista de acesso do membro não libera.
		if user != nil && user.ID != 0 && query.OrganizationID != nil && !db_helpers.IsStaffAdmin(user) {
			access, err := db_helpers.GetOrgAccess(*query.OrganizationID, user.ID, tx)
			if err != nil {
				return err
			}
			if access.Channels.Restricted() {
				visible := channels[:0]
				for _, ch := range channels {
					if access.Channels.Can(ch.ID) {
						visible = append(visible, ch)
					}
				}
				channels = visible
			}
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	if denied {
		c.JSON(http.StatusForbidden, []string{})
		return
	}
	c.JSON(http.StatusOK, channels)
}
