package profiles_username_route_group

import (
	"net/http"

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

// POST /profiles/:username/follow
// Segue perfis públicos; em perfis privados cria um pedido pendente.
func followProfile(c *gin.Context) {
	var body extra.OptionalOrg
	if !shared.BindJSON(c, &body) {
		return
	}
	username := c.Param("username")

	var status string
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePermFollow, tx)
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
		if actor.Profile.ID == target.ID {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}

		if blocked, err := db_helpers.IsBlockedBetween(actor.Profile.ID, target.ID, tx); err != nil {
			return err
		} else if blocked {
			return shared.Err(http.StatusForbidden, api_errors.Forbidden)
		}

		status = "accepted"
		notification := db_enums.NotificationFollow
		if target.IsPrivate {
			status = "pending"
			notification = db_enums.NotificationFollowRequest
		}
		existing, err := db_helpers.GetFollow(actor.Profile.ID, target.ID, tx)
		if err != nil {
			return err
		}
		// Quem já foi aceito continua aceito, mesmo que o perfil tenha virado privado.
		if existing != nil && (existing.Status == "accepted" || existing.Status == status) {
			status = existing.Status
			return nil
		}
		err = db_helpers.UpsertFollow(actor.Profile.ID, target.ID, status, tx)
		if err != nil {
			return err
		}
		// Notificação é melhor esforço: o savepoint evita que uma falha aborte a transação.
		_ = tx.Transaction(func(sp *gorm.DB) error {
			return db_helpers.Notify(target.ID, notification, &actor.Profile.ID, nil, tables.NotificationDetails{}, sp)
		})
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": status})
}
