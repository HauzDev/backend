package communities_name_routes_group

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

type createCommunityBody struct {
	Preset db_enums.CommunityCreationPreset `json:"preset" binding:"required,oneof=BASIC OPEN_SOURCE STUDY PRODUCT GAMEDEV"`
	extra.OptionalOrg
}

const createCommunityNameUsedCode = 1001

// POST /communities/:name
func createCommunity(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var body createCommunityBody
	if err := c.ShouldBindJSON(&body); err != nil || !extra.ValidateCommunityName(name) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	// Colide com GET /communities/search: ninguém pode usar, nem Admin.
	if strings.EqualFold(name, "search") {
		shared.Fail(c, http.StatusForbidden, createCommunityNameUsedCode)
		return
	}

	var community *tables.Community
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		if s, err := extra.SessionByCtx(c); err != nil || s == nil || s.Type != extra.SessionTokenTypeUser {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		if !db_helpers.IsStaffAdmin(user) && extra.IsCommunityNameBlocked(name) {
			return shared.Err(http.StatusForbidden, createCommunityNameUsedCode)
		}
		// Uma comunidade da organização só é criada por quem a administra.
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePermAdmin, tx)
		if err != nil {
			return err
		}

		existing, err := db_helpers.GetCommunityByName(name, tx)
		if err != nil {
			return err
		}
		if existing != nil {
			return shared.Err(http.StatusForbidden, createCommunityNameUsedCode)
		}

		// Os canais do preset saem no idioma da conta; sem um salvo, vale o do aparelho.
		settings, err := db_helpers.GetUserSettings(user.ID, tx)
		if err != nil {
			return err
		}
		language := settings.Language
		if language == "" {
			language = deviceLanguage(c.GetHeader("Accept-Language"))
		}

		community, err = db_helpers.CreateCommunity(name, actor.Profile, body.Preset, language, tx)
		if err != nil {
			return err
		}
		if community == nil {
			return shared.Err(http.StatusInternalServerError, api_errors.ServerError)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, community)
}

// deviceLanguage devolve o primeiro idioma suportado do Accept-Language, ou "" (português).
func deviceLanguage(header string) string {
	for _, tag := range strings.Split(header, ",") {
		tag, _, _ = strings.Cut(tag, ";")
		tag, _, _ = strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
		switch tag {
		case "pt", "en", "es", "fr":
			return tag
		}
	}
	return ""
}
