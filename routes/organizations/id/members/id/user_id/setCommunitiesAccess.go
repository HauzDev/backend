package organizations_id_members_id_user_id_routes_group

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// PUT /organizations/:id/members/id/:user_id/communities {restricted, communities: [nomes]}
// restricted=false remove a restrição. Quem também é restrito não pode liberar além do que tem.
func setCommunitiesAccess(c *gin.Context) {
	var body communitiesAccess
	if c.ShouldBindJSON(&body) != nil || len(body.Communities) > maxAllowedCommunities {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, target, err := accessTarget(c, tx, true)
		if err != nil || target == nil {
			return err
		}
		own, err := db_helpers.GetOrgAccess(target.OrganizationID, user.ID, tx)
		if err != nil {
			return err
		}
		limited := own.Communities.Restricted()
		if limited && !body.Restricted {
			return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
		}
		rows := []tables.OrganizationMemberCommunity{}
		seen := map[uint64]bool{}
		if body.Restricted {
			for _, name := range body.Communities {
				community, err := db_helpers.GetCommunityByName(strings.TrimSpace(name), tx)
				if err != nil {
					return err
				}
				if community == nil {
					return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
				}
				if limited && !own.Communities.Can(community.ID) {
					return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
				}
				if !seen[community.ID] {
					seen[community.ID] = true
					rows = append(rows, tables.OrganizationMemberCommunity{OrganizationID: target.OrganizationID, UserID: target.UserID, CommunityID: community.ID})
				}
			}
		}
		if err := db_helpers.ReplaceMemberCommunitiesAccess(target.OrganizationID, target.UserID, rows, body.Restricted, tx); err != nil {
			return err
		}
		return db_helpers.OrganizationAudit(tx, target.OrganizationID, user.ID, db_enums.OrganizationAuditCommunitiesAccess, tables.AuditDetails{TargetUserID: &target.UserID, Restricted: &body.Restricted, Communities: body.Communities})
	})
	if c.Writer.Written() {
		return
	}
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
