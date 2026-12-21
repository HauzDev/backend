package communities_name_channels_id_routes_group

import (
	"net/http"
	"strings"
	"unicode/utf8"

	communities_name_common "hauz.dev/api/routes/communities/name/common"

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

type updateChannelBody struct {
	extra.OptionalOrg
	Name     *string `json:"name"`
	ParentID *uint64 `json:"parent_id"`
	URL      *string `json:"url"` // só em canal de link
}

// PATCH /communities/:name/channels/:id
func updateChannel(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var body updateChannelBody
	if c.ShouldBindJSON(&body) != nil || !extra.ValidateCommunityName(name) || (body.Name == nil && body.ParentID == nil && body.URL == nil) ||
		(body.URL != nil && !extra.ValidateLinkURL(strings.TrimSpace(*body.URL))) ||
		(body.Name != nil && (strings.TrimSpace(*body.Name) == "" || utf8.RuneCountInString(*body.Name) > communities_name_common.MaxChannelName)) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	channelID, ok := shared.ParamID(c, "id", api_errors.MissingArgs)
	if !ok {
		return
	}

	var channel *tables.CommunityChannel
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

		channel, err = db_helpers.GetCommunityChannelByID(channelID, community, member, tx)
		if err != nil {
			return err
		}
		if channel == nil {
			return shared.Err(http.StatusNotFound, 1001)
		}
		if !db_helpers.ProfileHasPermissionCommunity(channel.Permissions, db_enums.CommunityPermChannelsManage) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}

		updates := map[string]interface{}{}
		if body.Name != nil {
			updates["name"] = strings.TrimSpace(*body.Name)
		}
		if body.ParentID != nil {
			parent, err := db_helpers.GetCommunityChannelByID(*body.ParentID, community, member, tx)
			if err != nil {
				return err
			}
			if parent == nil || parent.Type != db_enums.CommunityChannelTypeCategory || parent.ID == channel.ID || channel.Type == db_enums.CommunityChannelTypeCategory {
				return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
			}
			if !db_helpers.ProfileHasPermissionCommunity(parent.Permissions, db_enums.CommunityPermChannelsManage) {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
			updates["parent_id"] = parent.ID
		}
		if body.URL != nil {
			if channel.Type != db_enums.CommunityChannelTypeLink {
				return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
			}
			updates["url"] = strings.TrimSpace(*body.URL)
		}
		before := *channel
		if err := db_helpers.UpdateCommunityChannel(channel, community.ID, updates, tx); err != nil {
			return err
		}
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, db_enums.CommunityAuditChannelUpdated, tables.AuditDetails{ChannelID: &channel.ID, Name: &channel.Name, OldName: &before.Name, ParentID: channel.ParentID, OldParentID: before.ParentID})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, channel)
}
