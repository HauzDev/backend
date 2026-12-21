package user_profile_affiliation

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	"hauz.dev/api/routes/shared"
)

// GET /user/profile/affiliation?organization_id=
// affiliated_by é null sem filiação (ou enquanto a organização está suspensa).
func getAffiliation(c *gin.Context) {
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	var affiliatedBy *string
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		_, profile, err := affiliationActor(c, orgID, tx)
		if err != nil {
			return err
		}
		affiliatedBy = profile.AffiliatedBy
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"affiliated_by": affiliatedBy})
}
