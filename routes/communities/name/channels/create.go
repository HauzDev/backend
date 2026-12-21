package communities_name_channels_routes_group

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

// channelType aceita o tipo como número (como a API o devolve) ou como texto.
type channelType string

func (t *channelType) UnmarshalJSON(b []byte) error {
	*t = channelType(strings.Trim(string(b), `"`))
	return nil
}

type createChannelBody struct {
	extra.OptionalOrg
	Name     string      `json:"name" binding:"required"`
	ParentID *uint64     `json:"parent_id"`
	Type     channelType `json:"type" binding:"required,oneof=1 2 3"`
	URL      string      `json:"url"` // obrigatória no canal de link, proibida nos outros
}

// POST /communities/:name/channels
func createChannel(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var body createChannelBody
	err := c.ShouldBindJSON(&body)
	body.URL = strings.TrimSpace(body.URL)
	if err != nil || !extra.ValidateCommunityName(name) ||
		(body.Type == "2" && body.ParentID != nil) ||
		(body.Type == "3") != (body.URL != "") || (body.URL != "" && !extra.ValidateLinkURL(body.URL)) || strings.TrimSpace(body.Name) == "" ||
		utf8.RuneCountInString(body.Name) > communities_name_common.MaxChannelName {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var channel tables.CommunityChannel
	err = db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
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

		roles, err := db_helpers.GetProfileCommunityRoles(actor.Profile, community, tx)
		if err != nil {
			return err
		}
		if body.ParentID != nil {
			// Permissões de quem cria (sem o member, seriam as de convidado).
			member, err := db_helpers.ViewerMember(community, actor.Profile, tx)
			if err != nil {
				return err
			}
			parent, err := db_helpers.GetCommunityChannelByID(*body.ParentID, community, member, tx)
			if err != nil {
				return err
			}
			if parent == nil || parent.Type != db_enums.CommunityChannelTypeCategory {
				return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
			}
			if !db_helpers.ProfileHasPermissionCommunity(parent.Permissions, db_enums.CommunityPermChannelsManage) {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
		} else if !db_helpers.ProfileHasPermissionCommunity(db_helpers.GetProfileCommunityPermsByRoles(roles), db_enums.CommunityPermChannelsManage) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}

		channel = tables.CommunityChannel{
			Type:        db_enums.CommunityChannelType(body.Type[0] - '0'),
			Name:        strings.TrimSpace(body.Name),
			URL:         body.URL,
			CommunityID: community.ID,
			ParentID:    body.ParentID,
		}
		if err := db_helpers.CreateCommunityChannel(&channel, tx); err != nil {
			return err
		}
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, db_enums.CommunityAuditChannelCreated, tables.AuditDetails{ChannelID: &channel.ID, Name: &channel.Name, ParentID: channel.ParentID})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, channel)
}
