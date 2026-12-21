package moderation_verification_requests_routes_group

import (
	"net/http"
	"strings"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// PATCH /moderation/verification-requests/:id {status: APPROVED|REJECTED, note} (Admin)
func reviewVerificationRequest(c *gin.Context) {
	id, body, ok := guard.BindReview(c)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin)
		if err != nil {
			return err
		}
		var request tables.VerificationRequest
		if err := guard.LockPending(tx, &request, id); err != nil {
			return err
		}
		if request.Status != db_enums.RequestStatusPending {
			return shared.Err(http.StatusConflict, guard.InvalidState)
		}
		// Admin não aprova o próprio pedido (o Dono pode).
		if request.UserID == actor.ID && actor.Role < uint64(db_enums.UserRoleOwner) {
			return shared.Err(http.StatusForbidden, guard.AboveYou)
		}
		if body.Status == db_enums.RequestStatusApproved {
			// O selo vale para o nome conferido. Trava o perfil para o username não mudar até o commit.
			profile, err := db_helpers.GetProfileForUpdate(request.ProfileID, tx)
			if err != nil {
				return err
			}
			if !strings.EqualFold(profile.Username, request.Username) {
				return shared.Err(http.StatusConflict, guard.UsernameChanged)
			}
			if err := db_helpers.SetProfileVerification(request.ProfileID, db_enums.VerificationUser, tx); err != nil {
				return err
			}
		}
		err = db_helpers.ReviewRequest(&tables.VerificationRequest{}, id, body.Status, body.Note, actor.ID, tx)
		if err != nil {
			return err
		}
		if err := guard.NotifyUser(request.UserID, tables.NotificationDetails{Action: "verification_request", Status: string(body.Status), Note: body.Note}, tx); err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "verification_request_reviewed", tables.AuditDetails{RequestID: &id, Status: string(body.Status)})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
