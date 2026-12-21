package communities_name_channels_id_routes_group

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

// POST /communities/:name/channels/:id/seen
func seenChannel(c *gin.Context) {
	channelID, ok := shared.ParamID(c, "id", api_errors.MissingArgs)
	if !ok {
		return
	}
	var body extra.OptionalOrg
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
		channels, err := v.Channels(tx)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(channels, func(ch *tables.CommunityChannel) bool { return ch.ID == channelID }) {
			return shared.Err(http.StatusNotFound, communities_name_common.ChannelNotFound)
		}
		return db_helpers.MarkChannelSeen(v.Profile.ID, channelID, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
