package telemetry_routes_group

import (
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// Nome de página é um identificador fixo do cliente ("feed", "settings/privacy"), nunca texto livre.
var telemetryPageName = regexp.MustCompile(`^[a-z0-9][a-z0-9_/-]{0,63}$`)

const maxTelemetryItems = 50

type telemetryItem struct {
	Type     string `json:"type"`
	TargetID uint64 `json:"target_id"` // post e community_channel
	Name     string `json:"name"`      // page, profile e community
}

type telemetryBody struct {
	Items []telemetryItem `json:"items"`
	// Ações como organização não são registradas.
	OrganizationID *uint64 `json:"organization_id"`
}

func (i telemetryItem) valid() bool {
	switch i.Type {
	case db_helpers.TelemetryPage:
		return telemetryPageName.MatchString(i.Name)
	case db_helpers.TelemetryPost, db_helpers.TelemetryChannel:
		return i.TargetID != 0
	case db_helpers.TelemetryProfile, db_helpers.TelemetryCommunity:
		return i.Name != ""
	}
	return false
}

// parseTelemetry lê e valida {items: [...], organization_id}; responde 400 se algo for inválido.
func parseTelemetry(c *gin.Context) (telemetryBody, bool) {
	var body telemetryBody
	if !shared.BindJSON(c, &body) {
		return body, false
	}
	if len(body.Items) == 0 || len(body.Items) > maxTelemetryItems {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return body, false
	}
	for _, item := range body.Items {
		if !item.valid() {
			shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
			return body, false
		}
	}
	return body, true
}

// telemetryViewer devolve o perfil cujos sinais são registrados, ou nil quando nada deve ser gravado
// (ação como organização ou telemetria desligada pela conta).
func telemetryViewer(c *gin.Context, body telemetryBody, tx *gorm.DB) (*tables.Profile, error) {
	user, profile, err := shared.AuthProfile(c, tx)
	if err != nil {
		return nil, err
	}
	// Ações como organização não são registradas.
	if body.OrganizationID != nil || c.Query("organization_id") != "" {
		return nil, nil
	}
	if ok, err := db_helpers.TelemetryAllowed(user.ID, tx); err != nil || !ok {
		return nil, err
	}
	return profile, nil
}

// saveTelemetry grava um evento por item cujo alvo o perfil pode ver; os demais são ignorados.
func saveTelemetry(event string, items []telemetryItem, profile *tables.Profile, tx *gorm.DB) error {
	for _, item := range items {
		id, ok, err := telemetryTarget(item, profile, tx)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		e := tables.TelemetryEvent{ProfileID: profile.ID, Event: event, TargetType: item.Type, TargetID: id}
		if item.Type == db_helpers.TelemetryPage {
			e.Page = item.Name
		}
		if err := db_helpers.RecordTelemetry(e, tx); err != nil {
			return err
		}
	}
	return nil
}

// telemetryTarget devolve o ID do alvo, se o perfil puder vê-lo.
func telemetryTarget(item telemetryItem, profile *tables.Profile, tx *gorm.DB) (uint64, bool, error) {
	switch item.Type {
	case db_helpers.TelemetryPage:
		return 0, true, nil

	case db_helpers.TelemetryPost:
		post, err := db_helpers.GetPostByIDAndProfile(item.TargetID, profile, tx)
		if err != nil || post == nil {
			return 0, false, nil
		}
		return post.ID, true, nil

	case db_helpers.TelemetryProfile:
		target, err := db_helpers.GetProfileByUsername(item.Name, tx)
		if err != nil || target == nil {
			return 0, false, nil
		}
		blocked, err := db_helpers.IsBlockedBetween(profile.ID, target.ID, tx)
		return target.ID, !blocked, err

	case db_helpers.TelemetryCommunity:
		community, err := db_helpers.GetCommunityByName(item.Name, tx)
		if err != nil || community == nil || community.ID == 0 {
			return 0, false, nil
		}
		ok, err := db_helpers.CanProfileAccessCommunityMetadata(community, profile, tx)
		return community.ID, ok, err
	}

	channel, err := db_helpers.GetCommunityChannelStub(item.TargetID, tx)
	if err != nil || channel.ID == 0 {
		return 0, false, err
	}
	community, err := db_helpers.GetCommunityByID(channel.CommunityID, tx)
	if err != nil || community == nil {
		return 0, false, nil
	}
	member, err := db_helpers.ViewerMember(community, profile, tx)
	if err != nil {
		return 0, false, err
	}
	// Erro aqui é falta de acesso à comunidade.
	visible, err := db_helpers.GetCommunityChannelByID(channel.ID, community, member, tx)
	return channel.ID, err == nil && visible != nil, nil
}
