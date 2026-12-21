package profiles_username_acknowledgments_route_group

import (
	"net/http"
	"time"

	profiles_username_common "hauz.dev/api/routes/profiles/username/common"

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

type ackBody struct {
	extra.OptionalOrg
	Message string `json:"message" binding:"required"`
}

// POST /profiles/:username/acknowledgments
// Envia um reconhecimento. Ele fica pendente até o perfil aprovar.
func createAcknowledgment(c *gin.Context) {
	var body ackBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	message, valid := profiles_username_common.ValidAckText(body.Message)
	if !valid {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	username := c.Param("username")

	var ack tables.Acknowledgment
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePermAcknowledgmentsSend, tx)
		if err != nil {
			return err
		}
		target, err := db_helpers.GetProfileByUsername(username, tx)
		if err != nil {
			return err
		}
		if target == nil {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
		if target.ID == actor.Profile.ID {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		friends, err := db_helpers.AreFriends(actor.Profile.ID, target.ID, tx)
		if err != nil {
			return err
		}
		allowed, err := db_helpers.AudienceAllows(target, actor.Profile.ID, target.AcknowledgmentsFrom, tx)
		if err != nil {
			return err
		}
		if !friends || !allowed {
			return shared.Err(http.StatusForbidden, profiles_username_common.AckNotAllowed)
		}

		ack = tables.Acknowledgment{SenderID: actor.Profile.ID, ReceiverID: target.ID, Message: message, CreatedAt: time.Now()}
		if err := db_helpers.CreateAcknowledgment(&ack, tx); err != nil {
			return err
		}
		// Notificação é melhor esforço: o savepoint evita que uma falha aborte a transação.
		_ = tx.Transaction(func(sp *gorm.DB) error {
			return db_helpers.Notify(target.ID, db_enums.NotificationAcknowledgment, &actor.Profile.ID, nil, tables.NotificationDetails{AcknowledgmentID: &ack.ID}, sp)
		})
		ack.Sender = actor.Profile
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, ack)
}
