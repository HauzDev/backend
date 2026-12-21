package user_profile_route_group

import (
	"net/http"
	"time"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared"

	. "hauz.dev/api/db"
)

// GET /user/profile/verification
func getVerification(c *gin.Context) {
	var profile *_db.Profile
	var requests []_db.VerificationRequest
	err := GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, p, err := shared.AuthProfile(c, tx)
		if err != nil {
			return err
		}
		profile = p
		requests, err = db_helpers.ListUserVerificationRequests(user.ID, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	res := gin.H{"verification": profile.Verification, "request": nil, "next_allowed_at": nil}
	if len(requests) > 0 {
		requests[0].ReviewedBy = nil
		res["request"] = requests[0]
		if next := requests[0].CreatedAt.AddDate(0, verificationIntervalMonths, 0); next.After(time.Now()) {
			res["next_allowed_at"] = next.UTC()
		}
	}
	c.JSON(http.StatusOK, res)
}
