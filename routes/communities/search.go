package communities_routes_group

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

type searchCommunitiesQuery struct {
	Query string `form:"q"`
	Limit int    `form:"limit"`
}

// GET /communities/search
func searchCommunities(c *gin.Context) {
	var query searchCommunitiesQuery
	if err := c.ShouldBindQuery(&query); err != nil || strings.TrimSpace(query.Query) == "" || len(query.Query) > 100 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	if query.Limit == 0 {
		query.Limit = 20
	}
	if query.Limit < 1 || query.Limit > 50 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var communities []tables.Community
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		// Busca exige login.
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		if communities, err = db_helpers.SearchCommunities(query.Query, query.Limit, tx); err != nil {
			return err
		}
		return db_helpers.AttachActiveMembers(communities, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, communities)
}
