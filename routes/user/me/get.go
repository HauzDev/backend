package user_me

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /v1/user/me
func getMe(c *gin.Context) {
	var out gin.H
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		var username *string
		var avatar string
		if user.ProfileID != nil {
			profile, err := db_helpers.GetProfileRow(*user.ProfileID, tx)
			if err != nil {
				return err
			}
			if profile.ID != 0 {
				username, avatar = &profile.Username, profile.Avatar
			}
		}
		out = gin.H{"id": user.ID, "email": user.Email, "email_verified": user.EmailVerified, "role": user.Role, "otp_enabled": user.OTPEnabled, "username": username,
			"terms_accepted": user.TermsVersion == _db.CurrentTermsVersion, "terms_version": _db.CurrentTermsVersion}
		if avatar != "" {
			out["avatar"] = avatar
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
