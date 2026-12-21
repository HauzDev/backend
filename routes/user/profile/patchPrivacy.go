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

type privacyBody struct {
	extra.OptionalOrg
	IsPrivate           *bool                     `json:"is_private"`
	CommentsFrom        *db_enums.ProfileAudience `json:"comments_from"`
	HideFollowRelations *bool                     `json:"hide_follow_relations"`
	HideAchievements    *bool                     `json:"hide_achievements"`
}

// PATCH /v1/user/profile/privacy
// Ao deixar de ser privado, os pedidos para seguir pendentes são aceitos.
func patchPrivacy(c *gin.Context) {
	var body privacyBody
	if !shared.BindJSON(c, &body) {
		return
	}
	updates := map[string]interface{}{}
	if body.IsPrivate != nil {
		updates["is_private"] = *body.IsPrivate
	}
	if body.CommentsFrom != nil {
		if !body.CommentsFrom.Valid() {
			shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
			return
		}
		updates["comments_from"] = *body.CommentsFrom
	}
	if body.HideFollowRelations != nil {
		updates["hide_follow_relations"] = *body.HideFollowRelations
	}
	if body.HideAchievements != nil {
		updates["hide_achievements"] = *body.HideAchievements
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
			if body.IsPrivate != nil && !*body.IsPrivate {
				err := db_helpers.AcceptPendingFollowers(actor.Profile.ID, tx)
				if err != nil {
					return err
				}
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
	c.JSON(http.StatusOK, gin.H{"is_private": profile.IsPrivate, "comments_from": profile.CommentsFrom, "hide_follow_relations": profile.HideFollowRelations, "hide_achievements": profile.HideAchievements})
}
