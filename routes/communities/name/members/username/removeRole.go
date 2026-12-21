package communities_name_members_username_routes_group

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

// DELETE /communities/:name/members/:username/roles
func removeMemberRole(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	username := strings.TrimSpace(c.Param("username"))
	var body memberRoleBody
	if c.ShouldBindJSON(&body) != nil || !extra.ValidateCommunityName(name) || username == "" {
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
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}

		community, err := db_helpers.GetCommunityByName(name, tx)
		if err != nil {
			return err
		}
		if community == nil || community.ID == 0 {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		targetProfile, err := db_helpers.GetProfileByUsername(username, tx)
		if err != nil {
			return err
		}
		if targetProfile == nil {
			return shared.Err(http.StatusNotFound, api_errors.Forbidden)
		}
		target, err := db_helpers.GetCommunityMemberByProfile(community, targetProfile, tx)
		if err != nil {
			return err
		}
		if target == nil {
			return shared.Err(http.StatusNotFound, api_errors.Forbidden)
		}

		actorRoles, err := db_helpers.GetProfileCommunityRoles(actor.Profile, community, tx)
		if err != nil {
			return err
		}
		if !db_helpers.ProfileHasPermissionCommunity(db_helpers.GetProfileCommunityPermsByRoles(actorRoles), db_enums.CommunityPermManageRoles) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		// Só dá para mexer nos cargos de quem está abaixo de você (ou nos seus).
		if actor.Profile.ID != target.ProfileID {
			above, err := db_helpers.OutranksInCommunity(community, actor.Profile.ID, target.ProfileID, tx)
			if err != nil {
				return err
			}
			if !above {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
		}

		role, err := db_helpers.GetCommunityRoleByID(body.RoleID, community, tx)
		if err != nil {
			return err
		}
		if role == nil {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		// Cargo protegido de app: só o próprio app o tem, e só some quando ele sai.
		if role.AppID != nil {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		// O cargo de dono só muda de mãos pela transferência da comunidade.
		if role.Position == db_enums.CommunityRoleOwner {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		assignment, err := db_helpers.GetCommunityMemberRole(community, target, role, tx)
		if err != nil {
			return err
		}
		if assignment == nil {
			return shared.Err(http.StatusNotFound, api_errors.MissingArgs)
		}
		outranks := false
		for _, r := range actorRoles {
			if r.Position < role.Position {
				outranks = true
				break
			}
		}
		if !outranks {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		// Ao tirar um cargo de si mesmo, não pode perder permissões que os outros cargos não cobrem.
		if actor.Profile.ID == target.ProfileID {
			otherPerms := db_enums.CommunityPerm(0)
			for _, mr := range target.Roles {
				if mr.CommunityRoleID != role.ID {
					otherPerms |= mr.CommunityRole.Permissions
				}
			}
			if otherPerms&db_enums.CommunityPermAdmin != 0 {
				otherPerms = ^db_enums.CommunityPerm(0)
			}
			if role.Permissions&^otherPerms != 0 {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
		}

		if err := db_helpers.DeleteCommunityMemberRole(assignment, tx); err != nil {
			return err
		}
		if actor.Profile.ID != targetProfile.ID {
			db_helpers.TryNotify(targetProfile.ID, db_enums.NotificationCommunityRole, nil, nil, tables.NotificationDetails{CommunityName: community.Name, Action: "role_removed", Title: role.Name}, tx)
		}
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, db_enums.CommunityAuditMemberRoleRemoved, tables.AuditDetails{TargetProfileID: &targetProfile.ID, TargetUsername: targetProfile.Username, RoleID: &role.ID, Name: &role.Name})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
