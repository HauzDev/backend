package moderation_posts_id_routes_group

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// DELETE /moderation/posts/:id {reason} (Moderador)
func removePost(c *gin.Context) {
	id, ok := shared.ParamID(c, "id", api_errors.InvalidPost)
	if !ok {
		return
	}
	var body guard.ReasonBody
	if c.ShouldBindJSON(&body) != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := guard.RequireStaff(c, tx, db_enums.UserRoleModerator)
		if err != nil {
			return err
		}
		post, err := guard.PostForModeration(id, tx)
		if err != nil {
			return err
		}
		// Também vale para postagens já ocultadas pela comunidade: assim ela não consegue restaurar.
		if post.Deleted && post.RemovedBy != db_enums.PostRemovedByCommunity {
			return shared.Err(http.StatusConflict, guard.InvalidState)
		}
		updates := map[string]any{"deleted": true, "deleted_at": time.Now(), "removed_by": db_enums.PostRemovedByPlatform}
		if err := db_helpers.UpdatePostFields(post, updates, tx); err != nil {
			return err
		}
		db_helpers.TryNotify(post.ProfileID, db_enums.NotificationModeration, nil, &post.ID, tables.NotificationDetails{Action: "post_removed"}, tx)
		return guard.Audit(tx, user.ID, "post_removed", tables.AuditDetails{PostID: &id, Reason: body.Reason})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
