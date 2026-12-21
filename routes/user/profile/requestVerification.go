package user_profile_route_group

import (
	"net/http"
	"time"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"

	. "hauz.dev/api/db"
)

// POST /user/profile/verification
func requestVerification(c *gin.Context) {
	var body verificationBody
	if c.ShouldBindJSON(&body) != nil || !body.normalize() {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	var request _db.VerificationRequest
	err := GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, profile, err := shared.AuthProfile(c, tx)
		if err != nil {
			return err
		}
		if !user.EmailVerified && extra.EmailVerificationRequired() {
			return shared.Err(http.StatusForbidden, verificationEmailPending)
		}
		if profile.Verification != db_enums.VerificationNone {
			return shared.Err(http.StatusConflict, verificationAlready)
		}
		// Trava por conta, para duas requisições simultâneas não criarem dois pedidos.
		now := time.Now().UTC()
		recent, err := db_helpers.CountRecentVerificationRequests(user.ID, now.AddDate(0, -verificationIntervalMonths, 0), tx)
		if err != nil {
			return err
		}
		if recent > 0 {
			return shared.Err(http.StatusConflict, verificationTooSoon)
		}
		request = _db.VerificationRequest{
			UserID: user.ID, ProfileID: profile.ID, Username: profile.Username, FullName: body.FullName, Message: body.Message, Proof: body.Proof,
			Links: body.Links, Status: db_enums.RequestStatusPending, CreatedAt: now,
		}
		return db_helpers.CreateVerificationRequest(&request, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, request)
}
