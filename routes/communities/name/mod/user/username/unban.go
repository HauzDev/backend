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
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// auditUserUnbanned: ação de auditoria desta rota.
const auditUserUnbanned uint64 = 3

// POST /communities/:name/mod/user/:username/unban
func unban(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	username := strings.TrimSpace(c.Param("username"))
	if !extra.ValidateCommunityName(name) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	if !shared.BindJSON(c, &body) {
		return
	}
	if len(body.Reason) > 500 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, actor, err := shared.AuthProfile(c, tx)
		if err != nil {
			return err
		}
		community, err := db_helpers.GetCommunityByName(name, tx)
		if err != nil {
			return err
		}
		if community == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		if !db_helpers.ProfileHasCommunityPermission(actor, community, db_enums.CommunityPermManageMembers, tx) {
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

		if isMember && member.Status == db_enums.CommunityMemberStatusTypeBanned {
			err := db_helpers.UnbanCommunityMember(community.ID, target.ID, tx)
			if err != nil {
				return err
			}
			db_helpers.TryNotify(target.ID, db_enums.NotificationCommunityModeration, nil, nil, tables.NotificationDetails{CommunityName: community.Name, Action: "unbanned"}, tx)
		}

		return db_helpers.CommunityAudit(tx, community.ID, user.ID, auditUserUnbanned, tables.AuditDetails{TargetProfileID: &target.ID, TargetUsername: target.Username, Reason: body.Reason})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
