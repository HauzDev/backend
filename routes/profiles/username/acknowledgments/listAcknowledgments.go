package profiles_username_acknowledgments_route_group

import (
	"net/http"

	profiles_username_common "hauz.dev/api/routes/profiles/username/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /profiles/:username/acknowledgments?page=0&limit=20
// Lista os reconhecimentos aprovados do perfil, com comentários.
func listAcknowledgments(c *gin.Context) {
	username := c.Param("username")
	page, limit := shared.Page(c)

	var list []tables.Acknowledgment
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		viewer, err := db_helpers.GetProfileByUser(user, tx)
		if err != nil {
			return err
		}
		var viewerID uint64
		if viewer != nil {
			viewerID = viewer.ID
		}
		target, err := db_helpers.GetProfileByUsername(username, tx)
		if err != nil {
			return err
		}
		if target == nil {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
		// Quem foi bloqueado não encontra o perfil (como em GET /profiles/:username).
		if viewerID != 0 && !db_helpers.IsStaffAdmin(user) {
			blocked, err := db_helpers.HasBlocked(target.ID, viewerID, tx)
			if err != nil {
				return err
			}
			if blocked {
				return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
			}
		}
		visible, err := db_helpers.CanSeeProfileContent(target, viewerID, tx)
		if err != nil {
			return err
		}
		if !visible {
			return shared.Err(http.StatusForbidden, profiles_username_common.AckHidden)
		}

		list, err = db_helpers.ListApprovedAcknowledgments(target.ID, page, limit, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, list)
}
