package communities_name_channels_id_routes_group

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

// GET /communities/:name/channels/:id/permissions
func listChannelPermissions(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var query extra.OptionalOrg
	if c.ShouldBindQuery(&query) != nil || !extra.ValidateCommunityName(name) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	channelID, ok := shared.ParamID(c, "id", api_errors.MissingArgs)
	if !ok {
		return
	}

	var rolePerms []tables.CommunityChannelRolePerm
	var memberPerms []tables.CommunityChannelMemberPerm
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

		community, err := db_helpers.GetCommunityByName(name, tx)
		if err != nil {
			return err
		}
		if community == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		member, err := db_helpers.ViewerMember(community, actor.Profile, tx)
		if err != nil {
			return err
		}
		channel, err := db_helpers.GetCommunityChannelByID(channelID, community, member, tx)
		if err != nil {
			return err
		}
		if channel == nil {
			return shared.Err(http.StatusNotFound, 1001)
		}
		if !db_helpers.ProfileHasPermissionCommunity(channel.Permissions, db_enums.CommunityPermChannelsManage) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}

		rolePerms, err = db_helpers.ListChannelRolePerms(channel.ID, tx)
		if err != nil {
			return err
		}
		memberPerms, err = db_helpers.ListChannelMemberPerms(channel.ID, community.ID, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"role_permissions": rolePerms, "member_permissions": memberPerms})
}
