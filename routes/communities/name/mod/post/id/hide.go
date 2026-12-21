package communities_name_mod_post_id_routes_group

import (
	"net/http"
	"strings"
	"time"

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

const auditPostHidden uint64 = 1

// DELETE /communities/:name/mod/post/:id
func hidePost(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	if !extra.ValidateCommunityName(name) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	postID, ok := shared.ParamID(c, "id", api_errors.InvalidPost)
	if !ok {
		return
	}

	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		profile, err := db_helpers.GetProfileByUser(user, tx)
		if err != nil {
			return err
		}
		if profile == nil {
			return shared.Err(http.StatusForbidden, api_errors.NeedsProfile)
		}

		community, err := db_helpers.GetCommunityByName(name, tx)
		if err != nil {
			return err
		}
		if community == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		roles, err := db_helpers.GetProfileCommunityRoles(profile, community, tx)
		if err != nil {
			return err
		}
		if !db_helpers.ProfileHasPermissionCommunity(db_helpers.GetProfileCommunityPermsByRoles(roles), db_enums.CommunityPermPostDelete) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}

		postP, err := db_helpers.GetCommunityPostNotDeleted(postID, community.ID, tx)
		if err != nil {
			return err
		}
		post := *postP
		if post.ID == 0 {
			return shared.Err(http.StatusNotFound, api_errors.InvalidPost)
		}
		if post.ProfileID != profile.ID {
			outranks, err := db_helpers.OutranksInCommunity(community, profile.ID, post.ProfileID, tx)
			if err != nil {
				return err
			}
			// Postagens de quem não tem cargo acima de membro podem ser ocultadas por qualquer moderador.
			higher, err := db_helpers.CountMemberHigherRoles(community.ID, post.ProfileID, tx)
			if err != nil {
				return err
			}
			if !outranks && (higher > 0 || post.ProfileID == community.OwnerID) {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
		}
		now := time.Now()
		if err := db_helpers.HideCommunityPost(&post, now, tx); err != nil {
			return err
		}
		if post.ProfileID != profile.ID {
			db_helpers.TryNotify(post.ProfileID, db_enums.NotificationCommunityModeration, nil, &post.ID, tables.NotificationDetails{CommunityName: community.Name, Action: "post_hidden"}, tx)
		}
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, auditPostHidden, tables.AuditDetails{PostID: &postID, TargetProfileID: &post.ProfileID})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
