package communities_name_routes_group

import (
	"net/http"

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

// POST /communities/:name/seen
// Marca como lidos todos os canais que a pessoa vê na comunidade.
func seenCommunity(c *gin.Context) {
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
		forums := make([]*tables.CommunityChannel, 0, len(channels))
		for _, ch := range channels {
			if ch.Type == db_enums.CommunityChannelTypeForum {
				forums = append(forums, ch)
			}
		}
		return db_helpers.MarkChannelsSeen(v.Profile.ID, forums, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
