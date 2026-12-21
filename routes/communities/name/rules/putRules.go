package communities_name_rules_routes_group

import (
	"net/http"
	"slices"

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

// PUT /communities/:name/rules {channel_id?, rules}
// Regras da comunidade exigem Gerenciar comunidade; de canal, Gerenciar canais naquele canal.
func putRules(c *gin.Context) {
	var body struct {
		extra.OptionalOrg
		ChannelID uint64        `json:"channel_id"`
		Rules     []tables.Rule `json:"rules"`
	}
	if !shared.BindJSON(c, &body) {
		return
	}
	rules, ok := cleanRules(body.Rules, true)
	if !ok {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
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
		var channelName *string
		if body.ChannelID == 0 {
			if !db_helpers.ProfileHasCommunityPermission(v.Profile, v.Community, db_enums.CommunityPermManage, tx) {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
		} else {
			channels, err := v.Channels(tx)
			if err != nil {
				return err
			}
			i := slices.IndexFunc(channels, func(ch *tables.CommunityChannel) bool { return ch.ID == body.ChannelID })
			if i < 0 {
				return shared.Err(http.StatusNotFound, communities_name_common.ChannelNotFound)
			}
			if !db_helpers.ProfileHasPermissionCommunity(channels[i].Permissions, db_enums.CommunityPermChannelsManage) {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
			channelName = &channels[i].Name
		}
		changed, err := db_helpers.SaveRules(v.Community.ID, body.ChannelID, rules, tx)
		if err != nil || !changed {
			return err
		}
		details := tables.AuditDetails{Name: channelName}
		if body.ChannelID != 0 {
			details.ChannelID = &body.ChannelID
		}
		action := db_enums.CommunityAuditUpdated
		if body.ChannelID != 0 {
			action = db_enums.CommunityAuditChannelUpdated
		}
		return db_helpers.CommunityAudit(tx, v.Community.ID, v.User.ID, action, details)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
