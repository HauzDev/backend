package oauth2_routes_group

import (
	"net/http"

	oauth2common "hauz.dev/api/routes/oauth2/common"

	"github.com/gin-gonic/gin"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// GET /v1/oauth2/userinfo
// "sub" é o ID único e permanente da conta (texto). O resto depende dos escopos.
func userInfo(c *gin.Context) {
	tx := db.GetReadDB()
	t, ok := oauth2common.Bearer(c, db_helpers.ScopeIdentify, tx)
	if !ok {
		return
	}
	userP, err := db_helpers.GetUserRow(t.UserID, tx)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	user := *userP
	res := gin.H{"sub": oauth2common.FormatID(user.ID)}
	if db_helpers.HasScope(t.Scope, db_helpers.ScopeEmail) {
		res["email"] = user.Email
		res["email_verified"] = user.EmailVerified
	}
	if db_helpers.HasScope(t.Scope, db_helpers.ScopeProfile) {
		profile, err := db_helpers.GetProfileByUser(&user, tx)
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		if profile != nil {
			res["preferred_username"] = profile.Username
			res["name"] = profile.Name
			res["bio"] = profile.Bio
			res["pronoun"] = profile.Pronoun
			res["verification"] = profile.Verification
			if profile.AffiliatedBy != nil {
				res["affiliated_by"] = *profile.AffiliatedBy
			}
		}
	}
	c.JSON(http.StatusOK, res)
}
