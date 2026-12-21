package user_profile_affiliation

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// PATCH /user/profile/affiliation
// Troca a filiação atual por outra organização.
func changeAffiliation(c *gin.Context) {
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
		if profile.AffiliatedBy == nil {
			return shared.Err(http.StatusNotFound, notAffiliated)
		}
		if strings.EqualFold(*profile.AffiliatedBy, body.Username) {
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
