package profiles_username_route_group

import (
	"net/http"

	profiles_username_common "hauz.dev/api/routes/profiles/username/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// DELETE /profiles/:username/follow
// Deixa de seguir (ou cancela o pedido); responde igual se já não seguia. Desfaz também a marcação de
// melhor amigo nos dois sentidos, já que a amizade deixa de existir.
func unfollowProfile(c *gin.Context) {
	var body extra.OptionalOrg
	if !shared.BindJSON(c, &body) {
		return
	}
	username := c.Param("username")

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

		if err := db_helpers.DeleteFollow(actor.Profile.ID, target.ID, tx); err != nil {
			return err
		}
		// Cancelar o pedido some com a notificação de pedido de seguir (se já foi aceito, ela já não é pedido).
		if err := db_helpers.DeleteFollowRequestNotification(target.ID, actor.Profile.ID, tx); err != nil {
			return err
		}
		return db_helpers.UnsetBestFriend(target.ID, actor.Profile.ID, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": nil})
}
