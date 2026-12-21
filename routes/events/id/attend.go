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

// POST /events/:id/attendees
// Inscreve o perfil no evento. Inscritos recebem EVENT_REMINDER (até 3 horas antes), EVENT_STARTED e EVENT_UPDATED.
func attend(c *gin.Context) {
	eventID, ok := shared.ParamID(c, "id", events_common.EventNotFound)
	if !ok {
		return
	}
	var body extra.OptionalOrg
	if !shared.BindJSON(c, &body) {
		return
	}

	var count int64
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

		if ok, err := db_helpers.CanInteractInPostCommunity(post, actor.Profile.ID, tx); err != nil {
			return err
		} else if !ok {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		if !fragment.StartsAt.After(time.Now()) {
			return shared.Err(http.StatusBadRequest, events_common.EventStarted)
		}
		added, err := db_helpers.AddEventAttendee(fragment.ID, actor.Profile.ID, tx)
		if err != nil {
			return err
		}
		if added && post.ProfileID != actor.Profile.ID {
			db_helpers.TryNotify(post.ProfileID, db_enums.NotificationEventAttendee, &actor.Profile.ID, &post.ID, tables.NotificationDetails{EventID: &fragment.ID, Title: fragment.Title}, tx)
		}
		count, err = db_helpers.CountEventAttendees(fragment.ID, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"event_id": eventID, "attending": true, "attendees": count})
}
