package user_profile_acknowledgments_id

import (
	"net/http"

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

// DELETE /v1/user/profile/acknowledgments/:id
// Recusa (se pendente) ou remove (se aprovado) um reconhecimento do perfil.
func deleteAcknowledgment(c *gin.Context) {
	ackID, ok := shared.ParamID(c, "id", ackNotFound)
	if !ok {
		return
	}
	var body extra.OptionalOrg
	if !shared.BindJSON(c, &body) {
		return
	}

	var ack tables.Acknowledgment
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePermAcknowledgments, tx)
		if err != nil {
			return err
		}

		ackP, err := db_helpers.GetReceivedAcknowledgment(ackID, actor.Profile.ID, tx)
		if err != nil {
			return err
		}
		ack = *ackP
		if ack.ID == 0 {
			return shared.Err(http.StatusNotFound, ackNotFound)
		}

		return db_helpers.DeleteAcknowledgment(ack.ID, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
