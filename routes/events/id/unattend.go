package events_id_routes_group

import (
	"net/http"

	events_common "hauz.dev/api/routes/events/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// DELETE /events/:id/attendees
func unattend(c *gin.Context) {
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

		if err := db_helpers.RemoveEventAttendee(fragment.ID, actor.Profile.ID, tx); err != nil {
			return err
		}
		count, err = db_helpers.CountEventAttendees(fragment.ID, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"event_id": eventID, "attending": false, "attendees": count})
}
