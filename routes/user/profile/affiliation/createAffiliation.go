package user_profile_affiliation

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// POST /user/profile/affiliation
// Filia o seu perfil a uma organização da qual você é membro.
func createAffiliation(c *gin.Context) {
	var body affiliationRequest
	if !shared.BindJSON(c, &body) {
		return
	}
	if body.Username == "" {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var affiliatedBy *string
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, profile, err := affiliationActor(c, body.OrganizationID, tx)
		if err != nil {
			return err
		}
		if profile.AffiliatedBy != nil {
			return shared.Err(http.StatusConflict, alreadyAffiliated)
		}
		affiliatedBy, err = affiliate(user, profile, body, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"affiliated_by": affiliatedBy})
}
