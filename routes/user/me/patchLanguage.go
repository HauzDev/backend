package user_me

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

var languages = []string{"pt", "en", "es", "fr"}

type languageBody struct {
	Language *string `json:"language"`
}

// PATCH /v1/user/me/language
// Sem o campo, só devolve o idioma salvo.
func patchLanguage(c *gin.Context) {
	var body languageBody
	if !shared.BindJSON(c, &body) {
		return
	}
	if body.Language != nil && !slices.Contains(languages, *body.Language) {
		shared.FailErr(c, shared.Err(http.StatusBadRequest, api_errors.MissingArgs))
		return
	}

	var language string
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		settings, err := db_helpers.GetUserSettings(user.ID, tx)
		if err != nil {
			return err
		}
		language = settings.Language
		if body.Language == nil {
			return nil
		}
		language = *body.Language
		return db_helpers.UpdateUserSettings(user.ID, map[string]interface{}{"language": language}, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"language": language})
}
