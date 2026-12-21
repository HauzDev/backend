package user_account

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// POST /v1/user/account/unsubscribe?u=<conta>&t=<token>
// Cancela o resumo por e-mail. Não exige login: o token do link vale como prova. É também o endereço do
// "cancelar inscrição" de um clique do leitor de e-mail (List-Unsubscribe-Post).
func unsubscribe(c *gin.Context) {
	id, err := strconv.ParseUint(c.Query("u"), 10, 64)
	if err != nil || id == 0 || !shared.DigestTokenValid(id, c.Query("t")) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	if err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error { return shared.UnsubscribeDigest(id, tx) }); err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
