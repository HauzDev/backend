package user_profile_route_group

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

type settingsBody struct {
	extra.OptionalOrg
	AcknowledgmentsFrom        *db_enums.ProfileAudience `json:"acknowledgments_from"`
	AcknowledgmentCommentsFrom *db_enums.ProfileAudience `json:"acknowledgment_comments_from"`
}

// PATCH /v1/user/profile/settings
// Reconhecimentos sempre exigem amizade, então só FRIENDS, BEST_FRIENDS e NOBODY são aceitos.
func patchSettings(c *gin.Context) {
	var body settingsBody
	if !shared.BindJSON(c, &body) {
		return
	}
	validAudience := func(a db_enums.ProfileAudience) bool {
		return a == db_enums.ProfileAudienceFriends || a == db_enums.ProfileAudienceBestFriends || a == db_enums.ProfileAudienceNobody
	}
	updates := map[string]interface{}{}
	if body.AcknowledgmentsFrom != nil {
		if !validAudience(*body.AcknowledgmentsFrom) {
			shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
			return
		}
		updates["acknowledgments_from"] = *body.AcknowledgmentsFrom
	}
	if body.AcknowledgmentCommentsFrom != nil {
		if !validAudience(*body.AcknowledgmentCommentsFrom) {
			shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
			return
		}
		updates["acknowledgment_comments_from"] = *body.AcknowledgmentCommentsFrom
	}

	var profile *tables.Profile
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePermManagePrivacy, tx)
		if err != nil {
			return err
		}

		if len(updates) > 0 {
			if err := db_helpers.UpdateProfileFields(actor.Profile.ID, updates, tx); err != nil {
				return err
			}
		}
		profile, err = db_helpers.GetProfileByID(actor.Profile.ID, tx)
		if err != nil || profile == nil {
			return shared.Err(http.StatusInternalServerError, api_errors.ServerError)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"acknowledgments_from": profile.AcknowledgmentsFrom, "acknowledgment_comments_from": profile.AcknowledgmentCommentsFrom})
}
