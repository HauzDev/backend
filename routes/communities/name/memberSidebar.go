package communities_name_routes_group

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

// GET /communities/:name/sidebar ?channel_id= (login opcional)
// Contadores e lista de membros; exige ver algum canal (ou o canal pedido).
func getMemberSidebar(c *gin.Context) {
	var query struct {
		extra.OptionalOrg
		ChannelID uint64 `form:"channel_id"`
	}
	if c.ShouldBindQuery(&query) != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	var sidebar *db_helpers.MemberSidebar
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		v, err := communities_name_common.LoadViewer(c, query.OrganizationID, tx)
		if err != nil {
			return err
		}
		channels, err := v.Channels(tx)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(channels, func(ch *tables.CommunityChannel) bool {
			return ch.Type == db_enums.CommunityChannelTypeForum && (query.ChannelID == 0 || ch.ID == query.ChannelID)
		}) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		sidebar, err = db_helpers.BuildMemberSidebar(v.Community, query.ChannelID, v.ProfileID(), tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, sidebar)
}
