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

// DELETE /communities/:name/channels/:id
func deleteChannel(c *gin.Context) {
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

	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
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
		roles, err := db_helpers.GetProfileCommunityRoles(actor.Profile, community, tx)
		if err != nil {
			return err
		}
		if !db_helpers.ProfileHasPermissionCommunity(db_helpers.GetProfileCommunityPermsByRoles(roles), db_enums.CommunityPermChannelsManage) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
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

		// Postagens do canal (e dos subcanais, que caem junto) ficam marcadas como apagadas e soltas do canal,
		// para a exclusão do canal não apagar as linhas de vez.
		if err := db_helpers.DeleteCommunityChannelCascade(community.ID, channelID, tx); err != nil {
			return err
		}
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, db_enums.CommunityAuditChannelDeleted, tables.AuditDetails{ChannelID: &channel.ID, Name: &channel.Name})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
