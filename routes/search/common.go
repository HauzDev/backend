package search_routes_group

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// params lê q (1 a 100 caracteres) e limit (1 a 50, padrão 20); responde o erro e devolve ok false.
func params(c *gin.Context) (query string, limit int, ok bool) {
	query = strings.TrimSpace(c.Query("q"))
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if query == "" || utf8.RuneCountInString(query) > 100 || err != nil || limit < 1 || limit > 50 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return "", 0, false
	}
	return query, limit, true
}

// scope lê, além de q e limit, community e channel (id de um canal), que restringem a busca.
func scope(c *gin.Context) (db_helpers.SearchScope, int, bool) {
	query, limit, ok := params(c)
	if !ok {
		return db_helpers.SearchScope{}, 0, false
	}
	found := db_helpers.SearchScope{Query: query, Community: c.Query("community")}
	if raw := c.Query("channel"); raw != "" {
		id, err := strconv.ParseUint(raw, 10, 64)
		if err != nil || id == 0 {
			shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
			return db_helpers.SearchScope{}, 0, false
		}
		found.ChannelID = id
	}
	return found, limit, true
}

// viewer é o perfil de quem pesquisa: a busca exige login e perfil.
func viewer(c *gin.Context, tx *gorm.DB) (*tables.Profile, error) {
	user, err := db_helpers.GetAuthedUserFromContext(c, tx)
	if err != nil {
		return nil, err
	}
	if user == nil || user.ID == 0 {
		return nil, shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
	}
	profile, err := db_helpers.GetProfileByUser(user, tx)
	if err != nil || profile == nil {
		return nil, shared.Err(http.StatusForbidden, api_errors.NeedsProfile)
	}
	return profile, nil
}
