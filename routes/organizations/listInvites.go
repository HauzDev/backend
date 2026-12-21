package organizations_routes_group

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared"
)

type organizationInvite struct {
	OrganizationID uint64          `json:"organization_id"`
	Profile        *tables.Profile `json:"profile"`
	UserID         uint64          `json:"user_id"` // o seu, usado para aceitar ou recusar
	CreatedAt      time.Time       `json:"created_at"`
}

// GET /organizations/invites (convites pendentes para a própria conta)
func listInvites(c *gin.Context) {
	page, limit := shared.Page(c)
	out := []organizationInvite{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}
		pendingInvites, err := db_helpers.ListPendingOrganizationInvites(user.ID, page, limit, tx)
		if err != nil {
			return err
		}
		for _, m := range pendingInvites {
			org, err := db_helpers.GetOrganizationByID(m.OrganizationID, tx)
			if err != nil {
				return err
			}
			if org == nil {
				continue
			}
			profile, err := db_helpers.GetProfileByOrganization(org, tx)
			if err != nil {
				return err
			}
			out = append(out, organizationInvite{OrganizationID: org.ID, Profile: profile, UserID: user.ID, CreatedAt: m.CreatedAt})
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
