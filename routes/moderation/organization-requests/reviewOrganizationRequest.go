package moderation_organization_requests_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// PATCH /moderation/organization-requests/:id {status: APPROVED|REJECTED, note} (Admin)
func reviewOrganizationRequest(c *gin.Context) {
	id, body, ok := guard.BindReview(c)
	if !ok {
		return
	}
	var orgID *uint64
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin)
		if err != nil {
			return err
		}
		var request tables.OrganizationRequest
		if err := guard.LockPending(tx, &request, id); err != nil {
			return err
		}
		if request.Status != db_enums.RequestStatusPending {
			return shared.Err(http.StatusConflict, guard.InvalidState)
		}
		if body.Status == db_enums.RequestStatusApproved {
			// O username pode ter sido registrado depois do pedido.
			taken, err := db_helpers.GetProfileByUsername(request.LcUsername, tx)
			if err != nil {
				return err
			}
			if taken != nil {
				return shared.Err(http.StatusConflict, guard.UsernameTaken)
			}
			reserved, err := db_helpers.UsernameReserved(request.LcUsername, db_helpers.NameHolder{UserID: request.UserID}, tx)
			if err != nil {
				return err
			}
			if reserved {
				return shared.Err(http.StatusConflict, guard.UsernameTaken)
			}
			org, err := db_helpers.CreateOrganization(request.UserID, request.Username, request.Name, request.Bio, request.Pronoun, tx)
			if err != nil {
				return err
			}
			orgID = &org.ID
		}
		err = db_helpers.ReviewRequest(&tables.OrganizationRequest{}, id, body.Status, body.Note, actor.ID, tx)
		if err != nil {
			return err
		}
		if err := guard.NotifyUser(request.UserID, tables.NotificationDetails{Action: "organization_request", Status: string(body.Status), Username: request.Username, Note: body.Note}, tx); err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "organization_request_reviewed", tables.AuditDetails{RequestID: &id, Status: string(body.Status), TargetUsername: request.Username})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	if orgID != nil {
		c.JSON(http.StatusOK, gin.H{"id": *orgID})
		return
	}
	c.Status(http.StatusNoContent)
}
