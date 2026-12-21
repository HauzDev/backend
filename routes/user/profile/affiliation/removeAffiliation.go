package user_profile_affiliation

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared"
)

// DELETE /user/profile/affiliation
// Desfilia. Também vale com a organização suspensa (filiação escondida).
func removeAffiliation(c *gin.Context) {
	var body affiliationRequest
	if !shared.BindJSON(c, &body) {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, profile, err := affiliationActor(c, body.OrganizationID, tx)
		if err != nil {
			return err
		}
		if profile.AffiliatedOrganizationID == nil {
			return shared.Err(http.StatusNotFound, notAffiliated)
		}
		if err := db_helpers.SetProfileAffiliation(profile.ID, nil, tx); err != nil || body.OrganizationID == nil {
			return err
		}
		return db_helpers.OrganizationAudit(tx, *body.OrganizationID, user.ID, db_enums.OrganizationAuditAffiliationChanged, tables.AuditDetails{})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
