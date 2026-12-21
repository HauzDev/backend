package user_profile_acknowledgments

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /v1/user/profile/acknowledgments?status=pending|approved&page=0&limit=20&organization_id=
// Lista os reconhecimentos recebidos, incluindo os pendentes de aprovação.
func listOwnAcknowledgments(c *gin.Context) {
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	status := c.Query("status")
	if status != "" && status != "pending" && status != "approved" {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	page, limit := shared.Page(c)

	var list []tables.Acknowledgment
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePermAcknowledgments, tx)
		if err != nil {
			return err
		}

		list, err = db_helpers.ListReceivedAcknowledgments(actor.Profile.ID, status, page, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}
