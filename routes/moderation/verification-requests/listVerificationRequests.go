package moderation_verification_requests_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// GET /moderation/verification-requests?status=PENDING&page=0&limit=20 (Admin)
func listVerificationRequests(c *gin.Context) {
	status, ok := guard.QueryStatus(c)
	if !ok {
		return
	}
	page, limit := shared.Page(c)
	requests := []tables.VerificationRequest{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin); err != nil {
			return err
		}
		if err := func() (err error) {
			requests, err = db_helpers.ListVerificationRequestsByStatus(status, page, limit, tx)
			return
		}(); err != nil {
			return err
		}
		for i := range requests {
			profile, err := db_helpers.GetProfileByID(requests[i].ProfileID, tx)
			if err != nil {
				return err
			}
			requests[i].Profile = profile
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, requests)
}
