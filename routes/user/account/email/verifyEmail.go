package user_account_email

import (
	"net/http"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/db"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

const invalidEmailToken = 1001 // Link inválido, expirado, já usado ou de um e-mail que não é mais o da conta

type verifyEmailBody struct {
	Token string `json:"token" binding:"required,max=64"`
}

// POST /v1/user/account/email/verify
func verifyEmail(c *gin.Context) {
	var body verifyEmailBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	t, err := shared.TakeEmailToken(body.Token)
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	if t == nil {
		shared.Fail(c, http.StatusBadRequest, invalidEmailToken)
		return
	}
	affected, err := db_helpers.VerifyUserEmail(t.UserID, t.Email, db.GetWriteDB())
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}
	if affected == 0 {
		shared.Fail(c, http.StatusBadRequest, invalidEmailToken)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message_code": "EMAIL_VERIFIED", "message": ""})
}
