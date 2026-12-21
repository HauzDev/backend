package user_me

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

type privacyBody struct {
	AllowOrganizationInvites *bool `json:"allow_organization_invites"`
	SearchEngineIndexing     *bool `json:"search_engine_indexing"`
	TelemetryPostOpens       *bool `json:"telemetry_post_opens"`
	TelemetryCommentOpens    *bool `json:"telemetry_comment_opens"`
	TelemetryProfileViews    *bool `json:"telemetry_profile_views"`
	TelemetryCommunityViews  *bool `json:"telemetry_community_views"`
	TelemetryActivity        *bool `json:"telemetry_activity"`
}

// PATCH /v1/user/me/privacy
func patchPrivacy(c *gin.Context) {
	var body privacyBody
	if !shared.BindJSON(c, &body) {
		return
	}
	updates := map[string]interface{}{}
	if body.AllowOrganizationInvites != nil {
		updates["allow_organization_invites"] = *body.AllowOrganizationInvites
	}
	if body.SearchEngineIndexing != nil {
		updates["search_engine_indexing"] = *body.SearchEngineIndexing
	}

	// Desligar uma telemetria também apaga o que ela já registrou.
	forget := []string{}
	for column, value := range map[string]*bool{
		"telemetry_post_opens":      body.TelemetryPostOpens,
		"telemetry_comment_opens":   body.TelemetryCommentOpens,
		"telemetry_profile_views":   body.TelemetryProfileViews,
		"telemetry_community_views": body.TelemetryCommunityViews,
	} {
		if value == nil {
			continue
		}
		updates[column] = *value
		if !*value {
			forget = append(forget, db_helpers.OptionalTelemetry[column]...)
		}
	}

	forgetActivity := body.TelemetryActivity != nil && !*body.TelemetryActivity
	if body.TelemetryActivity != nil {
		updates[db_helpers.TelemetryFlag] = *body.TelemetryActivity
	}

	var settings *tables.UserSettings
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}

		// Garante que a linha de configurações existe antes de atualizar.
		if _, err := db_helpers.GetUserSettings(user.ID, tx); err != nil {
			return err
		}
		if len(updates) > 0 {
			if err := db_helpers.UpdateUserSettings(user.ID, updates, tx); err != nil {
				return err
			}
		}
		if len(forget) > 0 && user.ProfileID != nil {
			if err := db_helpers.ClearInterests(*user.ProfileID, tx, forget...); err != nil {
				return err
			}
		}
		if forgetActivity && user.ProfileID != nil {
			if err := db_helpers.ClearTelemetry(*user.ProfileID, tx); err != nil {
				return err
			}
		}
		settings, err = db_helpers.GetUserSettings(user.ID, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"allow_organization_invites": settings.AllowOrganizationInvites,
		"search_engine_indexing":     settings.SearchEngineIndexing,
		"telemetry_post_opens":       settings.TelemetryPostOpens,
		"telemetry_comment_opens":    settings.TelemetryCommentOpens,
		"telemetry_profile_views":    settings.TelemetryProfileViews,
		"telemetry_community_views":  settings.TelemetryCommunityViews,
		"telemetry_activity":         settings.TelemetryActivity,
	})
}
