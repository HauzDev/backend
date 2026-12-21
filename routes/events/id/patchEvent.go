package events_id_routes_group

import (
	"net/http"
	"strings"
	"time"

	events_common "hauz.dev/api/routes/events/common"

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

type patchEventBody struct {
	extra.OptionalOrg
	Title    *string    `json:"title"`
	Content  *string    `json:"content"` // Descrição
	StartsAt *time.Time `json:"starts_at"`
	Location *string    `json:"location"`
}

// PATCH /events/:id
// Edita o evento (exige "Gerenciar eventos" na comunidade). Todos os inscritos
// recebem EVENT_UPDATED. Mudar starts_at reinicia os lembretes.
func patchEvent(c *gin.Context) {
	eventID, ok := shared.ParamID(c, "id", events_common.EventNotFound)
	if !ok {
		return
	}
	var body patchEventBody
	if err := c.ShouldBindJSON(&body); err != nil ||
		(body.Title == nil && body.Content == nil && body.StartsAt == nil && body.Location == nil) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var updated tables.PostFragment
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}

		fragmentP, err := db_helpers.GetEventFragment(eventID, tx)
		if err != nil {
			return err
		}
		fragment := *fragmentP
		if fragment.ID == 0 || fragment.StartsAt == nil {
			return shared.Err(http.StatusNotFound, events_common.EventNotFound)
		}
		post, err := db_helpers.GetPostByIDAndProfile(fragment.PostID, actor.Profile, tx)
		if be := db_helpers.BlockedByAuthorErr(err); be != nil {
			return be
		}
		if err != nil || post == nil {
			return shared.Err(http.StatusNotFound, events_common.EventNotFound)
		}
		if post.CommunityID != nil {
			// Evento de comunidade: quem tem "Gerenciar eventos" edita, mesmo que não seja o autor.
			if err := events_common.RequireEventPerm(*post.CommunityID, actor.Profile, tx); err != nil {
				return err
			}
		} else {
			// Eventos antigos, sem comunidade: só o autor.
			if post.ProfileID != actor.Profile.ID {
				return shared.Err(http.StatusForbidden, api_errors.Forbidden)
			}
			if actor.Organization != nil && (post.OrgUserID == nil || *post.OrgUserID != user.ID) &&
				!db_helpers.UserHaveOrganizationPerm(user, actor.Organization, db_enums.OrganizationRolePermPostEdit, tx) {
				return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
			}
		}
		if !fragment.StartsAt.After(time.Now()) {
			return shared.Err(http.StatusBadRequest, events_common.EventStarted)
		}

		title, content, startsAt, location := fragment.Title, fragment.Content, *fragment.StartsAt, fragment.Location
		if body.Title != nil {
			title = strings.TrimSpace(*body.Title)
		}
		if body.Content != nil {
			content = strings.TrimSpace(*body.Content)
		}
		if body.StartsAt != nil {
			startsAt = body.StartsAt.UTC()
		}
		if body.Location != nil {
			location = strings.TrimSpace(*body.Location)
		}
		if err := events_common.ValidateEventFields(title, content, startsAt, location); err != nil {
			return shared.Err(http.StatusBadRequest, events_common.EventInvalidData)
		}
		changedStart := !startsAt.Equal(*fragment.StartsAt)
		if post.CommunityID != nil && post.ProfileID != actor.Profile.ID {
			err := db_helpers.CommunityAudit(tx, *post.CommunityID, user.ID, db_enums.CommunityAuditEventUpdated, tables.AuditDetails{PostID: &post.ID, TargetProfileID: &post.ProfileID})
			if err != nil {
				return err
			}
		}

		err = db_helpers.UpdateEventFragment(fragment.ID, post.ID, map[string]interface{}{
			"title": title, "content": content, "starts_at": startsAt, "location": location,
		}, time.Now(), tx)
		if err != nil {
			return err
		}
		if changedStart {
			err := db_helpers.SetEventAttendeeNotices(fragment.ID, false, false, tx)
			if err != nil {
				return err
			}
		}

		attendees, err := db_helpers.ListEventAttendeeIDs(fragment.ID, tx)
		if err != nil {
			return err
		}
		extraData := tables.NotificationDetails{EventID: &fragment.ID, Title: title, StartsAt: &startsAt, StartsAtChanged: &changedStart}
		for _, p := range attendees {
			// Notificação é melhor esforço: o savepoint evita que uma falha aborte a transação.
			_ = tx.Transaction(func(sp *gorm.DB) error {
				return db_helpers.Notify(p, db_enums.NotificationEventUpdated, &actor.Profile.ID, &post.ID, extraData, sp)
			})
		}

		got, err := db_helpers.GetPostFragmentByID(fragment.ID, tx)
		if err != nil {
			return err
		}
		updated = *got
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"event": updated})
}
