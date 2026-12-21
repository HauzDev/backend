package organizations_routes_group

import (
	db_helpers "hauz.dev/api/db/helpers"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared"
)

// GET /organizations/requests (os pedidos da própria conta)
func listRequests(c *gin.Context) {
	page, limit := shared.Page(c)
	requests := []tables.OrganizationRequest{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}

		requests, err = db_helpers.ListUserOrganizationRequests(user.ID, page, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	for i := range requests {
		requests[i].ReviewedBy = nil
	}
	c.JSON(http.StatusOK, requests)
}
