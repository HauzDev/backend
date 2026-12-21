package communities_name_mod_post_id_routes_group

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

const auditPostRestored uint64 = 7

// POST /communities/:name/mod/post/:id/restore
// Só restaura o que a moderação da comunidade ocultou (nunca o que o autor ou a plataforma removeram).
func restorePost(c *gin.Context) {
	postID, ok := shared.ParamID(c, "id", api_errors.InvalidPost)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, profile, err := shared.AuthProfile(c, tx)
		if err != nil {
			return err
		}
		community, err := db_helpers.GetCommunityByName(strings.TrimSpace(c.Param("name")), tx)
		if err != nil {
			return err
		}
		if community == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		if !db_helpers.ProfileHasCommunityPermission(profile, community, db_enums.CommunityPermPostDelete, tx) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		affected, err := db_helpers.RestoreCommunityPost(postID, community.ID, tx)
		if err != nil {
			return err
		}
		if affected == 0 {
			return shared.Err(http.StatusNotFound, api_errors.InvalidPost)
		}
		authorID, err := db_helpers.GetPostAuthorID(postID, tx)
		if err != nil {
			return err
		}
		db_helpers.TryNotify(authorID, db_enums.NotificationCommunityModeration, nil, &postID, tables.NotificationDetails{CommunityName: community.Name, Action: "post_restored"}, tx)
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, auditPostRestored, tables.AuditDetails{PostID: &postID, TargetProfileID: &authorID})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
