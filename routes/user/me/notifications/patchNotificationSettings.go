package user_me_notifications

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

// PATCH /v1/user/me/notifications
func patchNotificationSettings(c *gin.Context) {
	var body map[string]*bool
	if !shared.BindJSON(c, &body) {
		return
	}
	// "events" é o atalho para os três avisos dos eventos em que você se inscreveu.
	if v := body["events"]; v != nil {
		for _, key := range []string{"event_reminders", "event_started", "event_updates"} {
			if body[key] == nil {
				body[key] = v
			}
		}
	}
	updates := map[string]interface{}{}
	for _, p := range db_helpers.NotificationPreferences {
		if v := body[p.Key]; v != nil {
			updates["notify_"+p.Key] = *v
		}
	}

	// "email_important" liga ou desliga todos os avisos por e-mail; cada um também tem o seu toggle.
	if v := body["email_important"]; v != nil {
		for _, p := range db_helpers.EmailPreferences {
			if body[p.Key] == nil {
				body[p.Key] = v
			}
		}
	}
	emailTouched := body["email_important"] != nil
	for _, p := range db_helpers.EmailPreferences {
		if v := body[p.Key]; v != nil {
			updates[p.Key] = *v
			emailTouched = true
		}
	}
	if v := body["email_digest"]; v != nil {
		updates["email_digest"] = *v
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
		settings, err = db_helpers.GetUserSettings(user.ID, tx)
		if err != nil || !emailTouched {
			return err
		}
		// O geral fica ligado enquanto algum aviso por e-mail estiver ligado.
		any := false
		for _, p := range db_helpers.EmailPreferences {
			any = any || p.Enabled(settings)
		}
		if settings.EmailImportant != any {
			if err := db_helpers.UpdateUserSettings(user.ID, map[string]interface{}{"email_important": any}, tx); err != nil {
				return err
			}
			settings.EmailImportant = any
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	out := gin.H{"events": settings.NotifyEventReminders && settings.NotifyEventStarted && settings.NotifyEventUpdates}
	out["email_important"] = settings.EmailImportant
	out["email_digest"] = settings.EmailDigest
	for _, p := range db_helpers.EmailPreferences {
		out[p.Key] = p.Enabled(settings)
	}
	for _, p := range db_helpers.NotificationPreferences {
		out[p.Key] = p.Enabled(settings)
	}
	c.JSON(http.StatusOK, out)
}
