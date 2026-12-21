package oauth2_communities_routes_group

import (
	"net/http"

	oauth2common "hauz.dev/api/routes/oauth2/common"

	"github.com/gin-gonic/gin"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// GET /v1/oauth2/communities
func communities(c *gin.Context) {
	tx := db.GetReadDB()
	t, ok := oauth2common.Bearer(c, db_helpers.ScopeCommunities, tx)
	if !ok {
		return
	}
	list, err := oauth2common.MemberCommunities(t.UserID, "", tx)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	out := make([]gin.H, 0, len(list))
	for i := range list {
		forums, err := oauth2common.PublicForums(&list[i], tx)
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		channels := make([]gin.H, 0, len(forums))
		for _, ch := range forums {
			channels = append(channels, gin.H{"id": oauth2common.FormatID(ch.ID), "name": ch.Name})
		}
		out = append(out, gin.H{"name": list[i].Name, "description": list[i].Description, "channels": channels})
	}
	c.JSON(http.StatusOK, out)
}
