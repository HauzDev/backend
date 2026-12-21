package communities_name_mod_user_username_routes_group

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

// auditUserUnmuted: ação de auditoria desta rota.
const auditUserUnmuted uint64 = 6

// POST /communities/:name/mod/user/:username/unmute
func unmute(c *gin.Context) {
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, actor, err := shared.AuthProfile(c, tx)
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
		if !db_helpers.ProfileHasCommunityPermission(actor, community, db_enums.CommunityPermManageMembers, tx) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		target, err := db_helpers.GetProfileByUsername(strings.TrimSpace(c.Param("username")), tx)
		if err != nil {
			return err
		}
		if target == nil {
			return shared.Err(http.StatusNotFound, 1001)
		}
		// Só dá para moderar quem está abaixo de você na hierarquia de cargos.
		outranks, err := db_helpers.OutranksInCommunity(community, actor.ID, target.ID, tx)
		if err != nil {
			return err
		}
		if !outranks {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		affected, err := db_helpers.UnmuteCommunityMember(community.ID, target.ID, tx)
		if err != nil {
			return err
		}
		if affected == 0 {
			return shared.Err(http.StatusNotFound, 1001)
		}
		db_helpers.TryNotify(target.ID, db_enums.NotificationCommunityModeration, nil, nil, tables.NotificationDetails{CommunityName: community.Name, Action: "unmuted"}, tx)
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, auditUserUnmuted, tables.AuditDetails{TargetProfileID: &target.ID, TargetUsername: target.Username})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
