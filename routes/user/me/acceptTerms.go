package user_me

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

type acceptTermsBody struct {
	Version string `json:"version" binding:"required"`
}

// POST /v1/user/me/terms
// Aceita a versão atual dos Termos e da Política de Privacidade; a versão enviada precisa ser a vigente,
// para ninguém aceitar sem ter visto o texto novo.
func acceptTerms(c *gin.Context) {
	var body acceptTermsBody
	if !shared.BindJSON(c, &body) {
		return
	}
	if body.Version != _db.CurrentTermsVersion {
		shared.Fail(c, http.StatusConflict, api_errors.TermsRequired)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}
		return db_helpers.AcceptTerms(user.ID, _db.CurrentTermsVersion, time.Now(), tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
