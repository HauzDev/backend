package profiles_username_route_group

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /profiles/:username/followers?q=&page=0&limit=20&organization_id=
// q filtra por parte do nome ou do username (até 100 caracteres).
// Lista quem segue o perfil.
func listFollowers(c *gin.Context) {
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	page, limit := shared.Page(c)
	search := strings.TrimSpace(c.Query("q"))
	if utf8.RuneCountInString(search) > 100 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var list []db_helpers.FollowListItem
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		target, viewerID, err := followListAccess(c, orgID, tx)
		if err != nil {
			return err
		}
		list, err = db_helpers.ListProfileFollowers(target.ID, viewerID, search, page, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}
