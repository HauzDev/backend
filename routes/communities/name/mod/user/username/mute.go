package communities_name_mod_user_username_routes_group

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

// auditUserMuted: ação de auditoria desta rota.
const auditUserMuted uint64 = 5

// POST /communities/:name/mod/user/:username/mute
func mute(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	username := strings.TrimSpace(c.Param("username"))
	if !extra.ValidateCommunityName(name) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	var body struct {
		Reason   string `json:"reason"`
		Duration int    `json:"duration_minutes"`
	}
	if c.ShouldBindJSON(&body) != nil || len(body.Reason) > 500 || body.Duration < 1 || body.Duration > 525600 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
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
		actor, err := db_helpers.GetProfileByUser(user, tx)
		if err != nil {
			return err
		}
		if actor == nil {
			return shared.Err(http.StatusForbidden, api_errors.NeedsProfile)
		}

		community, err := db_helpers.GetCommunityByName(name, tx)
		if err != nil {
			return err
		}
		if community == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		roles, err := db_helpers.GetProfileCommunityRoles(actor, community, tx)
		if err != nil {
			return err
		}
		if !db_helpers.ProfileHasPermissionCommunity(db_helpers.GetProfileCommunityPermsByRoles(roles), db_enums.CommunityPermManageMembers) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}

		target, err := db_helpers.GetProfileByUsername(username, tx)
		if err != nil {
			return err
		}
		if target == nil || target.ID == actor.ID {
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
		memberP, err := db_helpers.FindCommunityMember(community.ID, target.ID, tx)
		if err != nil {
			return err
		}
		member := *memberP
		isMember := member.ProfileID != 0
		now := time.Now()

		if !isMember || member.Status != db_enums.CommunityMemberStatusTypeActive {
			return shared.Err(http.StatusNotFound, 1001)
		}
		until := now.Add(time.Duration(body.Duration) * time.Minute)
		err = db_helpers.MuteCommunityMember(community.ID, target.ID, until, tx)
		if err != nil {
			return err
		}

		db_helpers.TryNotify(target.ID, db_enums.NotificationCommunityModeration, nil, nil, tables.NotificationDetails{CommunityName: community.Name, Action: "muted", Until: &until}, tx)
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, auditUserMuted, tables.AuditDetails{TargetProfileID: &target.ID, TargetUsername: target.Username, Reason: body.Reason, DurationMinutes: &body.Duration})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
