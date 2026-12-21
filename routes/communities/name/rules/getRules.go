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

type rulesResponse struct {
	Community *db_helpers.RuleState `json:"community"`
	Channel   *db_helpers.RuleState `json:"channel,omitempty"`
}

// GET /communities/:name/rules ?channel_id= (login opcional)
func getRules(c *gin.Context) {
	var query struct {
		extra.OptionalOrg
		ChannelID uint64 `form:"channel_id"`
	}
	if c.ShouldBindQuery(&query) != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	var resp rulesResponse
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		v, err := communities_name_common.LoadViewer(c, query.OrganizationID, tx)
		if err != nil {
			return err
		}
		if resp.Community, err = db_helpers.GetRuleState(v.Community.ID, 0, v.ProfileID(), tx); err != nil || query.ChannelID == 0 {
			return err
		}
		channels, err := v.Channels(tx)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(channels, func(ch *tables.CommunityChannel) bool { return ch.ID == query.ChannelID }) {
			return shared.Err(http.StatusNotFound, communities_name_common.ChannelNotFound)
		}
		resp.Channel, err = db_helpers.GetRuleState(v.Community.ID, query.ChannelID, v.ProfileID(), tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}
