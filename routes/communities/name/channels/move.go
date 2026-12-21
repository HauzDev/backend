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

// Exatamente um destino: antes ou depois de outro canal (assumindo a categoria dele),
// no fim de uma categoria (parent_id) ou no fim dos canais sem categoria (root).
type moveChannelBody struct {
	extra.OptionalOrg
	ChannelID uint64  `json:"channel_id" binding:"required"`
	BeforeID  *uint64 `json:"before_id"`
	AfterID   *uint64 `json:"after_id"`
	ParentID  *uint64 `json:"parent_id"`
	Root      bool    `json:"root"`
}

// PATCH /communities/:name/channels
// Muda um canal ou categoria de lugar.
func moveChannel(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var body moveChannelBody
	err := c.ShouldBindJSON(&body)
	destinations := 0
	for _, set := range []bool{body.BeforeID != nil, body.AfterID != nil, body.ParentID != nil, body.Root} {
		if set {
			destinations++
		}
	}
	if err != nil || !extra.ValidateCommunityName(name) || destinations != 1 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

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

		// Só se mexe no que se vê e se pode gerenciar.
		manageable := func(id uint64) (*tables.CommunityChannel, error) {
			channel, err := db_helpers.GetCommunityChannelByID(id, community, member, tx)
			if err != nil {
				return nil, err
			}
			if channel == nil {
				return nil, shared.Err(http.StatusNotFound, 1001)
			}
			if !db_helpers.ProfileHasPermissionCommunity(channel.Permissions, db_enums.CommunityPermChannelsManage) {
				return nil, shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
			return channel, nil
		}

		channel, err := manageable(body.ChannelID)
		if err != nil {
			return err
		}
		var parent *uint64
		var target uint64
		switch {
		case body.ParentID != nil:
			parent = body.ParentID
		case body.BeforeID != nil, body.AfterID != nil:
			id := body.BeforeID
			if id == nil {
				id = body.AfterID
			}
			other, err := manageable(*id)
			if err != nil {
				return err
			}
			target, parent = other.ID, other.ParentID
			// Categoria se ordena entre categorias; canal, entre canais.
			if other.ID == channel.ID || (other.Type == db_enums.CommunityChannelTypeCategory) != (channel.Type == db_enums.CommunityChannelTypeCategory) {
				return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
			}
		}
		if channel.Type == db_enums.CommunityChannelTypeCategory {
			if body.ParentID != nil || body.Root {
				return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
			}
		} else if parent != nil && (channel.ParentID == nil || *channel.ParentID != *parent) {
			category, err := manageable(*parent)
			if err != nil {
				return err
			}
			if category.Type != db_enums.CommunityChannelTypeCategory {
				return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
			}
		}

		if err := db_helpers.MoveCommunityChannel(community.ID, channel.ID, parent, target, body.AfterID != nil, tx); err != nil {
			return err
		}
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, db_enums.CommunityAuditChannelUpdated, tables.AuditDetails{ChannelID: &channel.ID, Name: &channel.Name, OldName: &channel.Name, ParentID: parent, OldParentID: channel.ParentID})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
