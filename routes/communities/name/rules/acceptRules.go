package communities_name_rules_routes_group

import (
	"net/http"
	"slices"

	communities_name_common "hauz.dev/api/routes/communities/name/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

const rulesChanged = 1002 // As regras mudaram desde que foram lidas

// POST /communities/:name/rules/accept {channel_id?, community_version, channel_version?}
func acceptRules(c *gin.Context) {
	var body struct {
		extra.OptionalOrg
		ChannelID        uint64 `json:"channel_id"`
		CommunityVersion uint64 `json:"community_version"`
		ChannelVersion   uint64 `json:"channel_version"`
	}
	if !shared.BindJSON(c, &body) {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		v, err := communities_name_common.LoadViewer(c, body.OrganizationID, tx)
		if err != nil {
			return err
		}
		if v.Profile == nil {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		scopes := map[uint64]uint64{0: body.CommunityVersion}
		if body.ChannelID != 0 {
			channels, err := v.Channels(tx)
			if err != nil {
				return err
			}
			if !slices.ContainsFunc(channels, func(ch *tables.CommunityChannel) bool { return ch.ID == body.ChannelID }) {
				return shared.Err(http.StatusNotFound, communities_name_common.ChannelNotFound)
			}
			scopes[body.ChannelID] = body.ChannelVersion
		}
		for channelID, version := range scopes {
			state, err := db_helpers.GetRuleState(v.Community.ID, channelID, v.Profile.ID, tx)
			if err != nil {
				return err
			}
			if state.Version != version {
				return shared.Err(http.StatusConflict, rulesChanged)
			}
			if err := db_helpers.AcceptRules(v.Community.ID, channelID, v.Profile.ID, version, tx); err != nil {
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
