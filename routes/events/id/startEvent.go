package events_id_routes_group

import (
	"net/http"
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

// POST /events/:id/start
// Começa o evento agora, antes do horário marcado (exige "Gerenciar eventos").
// starts_at passa a ser o momento atual e todos os inscritos recebem EVENT_STARTED na hora.
func startEvent(c *gin.Context) {
	eventID, ok := shared.ParamID(c, "id", events_common.EventNotFound)
	if !ok {
		return
	}
	var body extra.OptionalOrg
	if !shared.BindJSON(c, &body) {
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
			if err := events_common.RequireEventPerm(*post.CommunityID, actor.Profile, tx); err != nil {
				return err
			}
		} else {
			if post.ProfileID != actor.Profile.ID {
				return shared.Err(http.StatusForbidden, api_errors.Forbidden)
			}
			if actor.Organization != nil && (post.OrgUserID == nil || *post.OrgUserID != user.ID) &&
				!db_helpers.UserHaveOrganizationPerm(user, actor.Organization, db_enums.OrganizationRolePermPostEdit, tx) {
				return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
			}
		}
		now := time.Now().UTC()
		if !fragment.StartsAt.After(now) {
			return shared.Err(http.StatusBadRequest, events_common.EventStarted)
		}
		if post.CommunityID != nil && post.ProfileID != actor.Profile.ID {
			err := db_helpers.CommunityAudit(tx, *post.CommunityID, user.ID, db_enums.CommunityAuditEventUpdated, tables.AuditDetails{PostID: &post.ID, TargetProfileID: &post.ProfileID})
			if err != nil {
				return err
			}
		}

		if err := db_helpers.UpdateEventFragment(fragment.ID, post.ID, map[string]interface{}{"starts_at": now}, now, tx); err != nil {
			return err
		}
		// Marca os dois avisos como enviados: o job não repete o lembrete nem o início.
		if err := db_helpers.SetEventAttendeeNotices(fragment.ID, true, true, tx); err != nil {
			return err
		}

		attendees, err := db_helpers.ListEventAttendeeIDs(fragment.ID, tx)
		if err != nil {
			return err
		}
		details := tables.NotificationDetails{EventID: &fragment.ID, Title: fragment.Title, StartsAt: &now}
		for _, p := range attendees {
			// Melhor esforço: o savepoint impede que uma falha aborte a transação.
			_ = tx.Transaction(func(sp *gorm.DB) error {
				return db_helpers.Notify(p, db_enums.NotificationEventStarted, &actor.Profile.ID, &post.ID, details, sp)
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
