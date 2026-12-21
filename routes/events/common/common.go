// Package events_common reúne o que as rotas de eventos (em qualquer pasta) compartilham.
package events_common

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

const (
	EventNotFound     = 1001 // Evento não existe, foi apagado ou você não pode ver
	EventStarted      = 1002 // O evento já começou
	EventInvalidData  = 1003 // Campos inválidos
	EventRulesPending = 1007 // Falta aceitar as regras
)

const (
	MaxEventAheadDays     = 365
	MaxEventTitleLength   = 200
	MaxEventDescription   = 2000
	MaxEventLocationChars = 200
)

func ValidateEventFields(title string, description string, startsAt time.Time, location string) error {
	if strings.TrimSpace(title) == "" || utf8.RuneCountInString(title) > MaxEventTitleLength {
		return errors.New("title é obrigatório (até 200 caracteres)")
	}
	if utf8.RuneCountInString(description) > MaxEventDescription {
		return errors.New("content pode ter até 2000 caracteres")
	}
	if utf8.RuneCountInString(location) > MaxEventLocationChars {
		return errors.New("location pode ter até 200 caracteres")
	}
	now := time.Now()
	if !startsAt.After(now) || startsAt.After(now.AddDate(0, 0, MaxEventAheadDays)) {
		return errors.New("starts_at deve estar no futuro, em até 365 dias")
	}
	return nil
}

// requireEventPerm exige "Gerenciar eventos" na comunidade e que o perfil não esteja banido nem mutado.
func RequireEventPerm(communityID uint64, profile *tables.Profile, tx *gorm.DB) error {
	community, err := db_helpers.GetCommunityByID(communityID, tx)
	if err != nil {
		return err
	}
	if community == nil || !db_helpers.ProfileHasCommunityPermission(profile, community, db_enums.CommunityPermManageEvents, tx) {
		return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
	}
	restricted, err := db_helpers.ProfileRestrictedInCommunity(community.ID, profile.ID, tx)
	if err != nil {
		return err
	}
	if restricted {
		return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
	}
	return nil
}
