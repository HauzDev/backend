package communities_name_mod_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	communities_mod_common "hauz.dev/api/routes/communities/name/mod/common"
	"hauz.dev/api/routes/shared"
)

// GET /communities/:name/mod/bans
func listBans(c *gin.Context) {
	page, limit := shared.Page(c)
	out := []gin.H{}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		members, err := communities_mod_common.MembersWithStatus(c, db_enums.CommunityMemberStatusTypeBanned, page, limit, tx)
		if err != nil {
			return err
		}
		for _, m := range members {
			out = append(out, gin.H{"profile": m.Profile, "reason": m.BanReason, "banned_until": m.BannedUntil})
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
