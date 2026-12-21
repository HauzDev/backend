package communities_name_channels_id_routes_group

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

type channelPermissionsBody struct {
	extra.OptionalOrg
	RoleID       *uint64                `json:"role_id"`
	ProfileID    *uint64                `json:"profile_id"`
	AllowedPerms db_enums.CommunityPerm `json:"allowed_perms"`
	DeniedPerms  db_enums.CommunityPerm `json:"denied_perms"`
}

// Permissões que podem ser sobrescritas por canal.
const channelPermissionMask = db_enums.CommunityPermPost | db_enums.CommunityPermViewPost |
	db_enums.CommunityPermComment | db_enums.CommunityPermPostDelete | db_enums.CommunityPermPinPost |
	db_enums.CommunityPermViewChannels | db_enums.CommunityPermChannelsManage | db_enums.CommunityPermShareExternal

// PATCH /communities/:name/channels/:id/permissions
// Define (ou remove, com allowed_perms e denied_perms zerados) a sobrescrita de um cargo ou de um membro.
func updateChannelPermissions(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var body channelPermissionsBody
	if c.ShouldBindJSON(&body) != nil || !extra.ValidateCommunityName(name) ||
		(body.RoleID == nil) == (body.ProfileID == nil) ||
		(body.RoleID != nil && *body.RoleID == 0) || (body.ProfileID != nil && *body.ProfileID == 0) ||
		body.AllowedPerms&body.DeniedPerms != 0 || (body.AllowedPerms|body.DeniedPerms)&^channelPermissionMask != 0 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	channelID, ok := shared.ParamID(c, "id", api_errors.MissingArgs)
	if !ok {
		return
	}
	clear := body.AllowedPerms == 0 && body.DeniedPerms == 0

	var result interface{}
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
		if community == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		member, err := db_helpers.ViewerMember(community, actor.Profile, tx)
		if err != nil {
			return err
		}
		roles, err := db_helpers.GetProfileCommunityRoles(actor.Profile, community, tx)
		if err != nil {
			return err
		}
		channel, err := db_helpers.GetCommunityChannelByID(channelID, community, member, tx)
		if err != nil {
			return err
		}
		if channel == nil {
			return shared.Err(http.StatusNotFound, 1001)
		}
		if !db_helpers.ProfileHasPermissionCommunity(channel.Permissions, db_enums.CommunityPermChannelsManage) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}

		// Só é possível conceder o que se tem (na comunidade ou na categoria) e negar o que não se tem no canal.
		grantable := db_helpers.GetProfileCommunityPermsByRoles(roles)
		if channel.Type == db_enums.CommunityChannelTypeCategory {
			grantable |= channel.Permissions
		} else if channel.ParentID != nil {
			category, err := db_helpers.GetCommunityChannelByID(*channel.ParentID, community, member, tx)
			if err != nil {
				return err
			}
			if category != nil && category.Type == db_enums.CommunityChannelTypeCategory {
				grantable |= category.Permissions
			}
		}
		if grantable&db_enums.CommunityPermAdmin != 0 {
			grantable = channelPermissionMask
		} else {
			grantable &^= db_enums.CommunityPermAdmin
		}
		actorChannelPerms := channel.Permissions &^ db_enums.CommunityPermAdmin
		if channel.Permissions&db_enums.CommunityPermAdmin != 0 {
			actorChannelPerms = channelPermissionMask
		}
		if body.AllowedPerms&^grantable != 0 || body.DeniedPerms&^actorChannelPerms != 0 {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}

		// details guarda o que o registro mostra; os valores antigos são lidos antes da mudança.
		details := tables.AuditDetails{ChannelID: &channel.ID, Name: &channel.Name, RoleID: body.RoleID, TargetProfileID: body.ProfileID}
		logged := func(err error) error {
			if err != nil {
				return err
			}
			allowed, denied := uint64(body.AllowedPerms), uint64(body.DeniedPerms)
			details.AllowedPerms, details.DeniedPerms = &allowed, &denied
			return db_helpers.CommunityAudit(tx, community.ID, user.ID, db_enums.CommunityAuditChannelPermissions, details)
		}

		if body.RoleID != nil {
			role, err := db_helpers.GetCommunityRoleByID(*body.RoleID, community, tx)
			if err != nil {
				return err
			}
			actorPosition := uint8(db_enums.CommunityRoleGuest)
			for _, r := range roles {
				if r.Position < actorPosition {
					actorPosition = r.Position
				}
			}
			if role == nil || role.Position <= actorPosition {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
			details.RoleName = &role.Name
			old, err := db_helpers.GetChannelRolePerm(channel.ID, role.ID, tx)
			if err != nil {
				return err
			}
			oldAllowed, oldDenied := uint64(old.AllowedPerms), uint64(old.DeniedPerms)
			details.OldAllowedPerms, details.OldDeniedPerms = &oldAllowed, &oldDenied
			if clear {
				return logged(db_helpers.DeleteChannelRolePerm(channel.ID, role.ID, tx))
			}
			override := tables.CommunityChannelRolePerm{CommunityChannelID: channel.ID, CommunityRoleID: role.ID, AllowedPerms: body.AllowedPerms, DeniedPerms: body.DeniedPerms}
			result = override
			return logged(db_helpers.SaveChannelRolePerm(&override, tx))
		}

		targetP, err := db_helpers.FindActiveCommunityMember(community.ID, *body.ProfileID, tx)
		if err != nil {
			return err
		}
		target := *targetP
		if target.ProfileID == 0 {
			return shared.Err(http.StatusNotFound, api_errors.NoCommunityPerm)
		}
		// Como nos cargos: só dá para sobrescrever membros abaixo de você (ou você mesmo).
		if target.ProfileID != actor.Profile.ID {
			outranks, err := db_helpers.OutranksInCommunity(community, actor.Profile.ID, target.ProfileID, tx)
			if err != nil {
				return err
			}
			if !outranks {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
		}
		// Ninguém retira uma negação imposta a si mesmo (só quem é Admin no canal).
		if target.ProfileID == actor.Profile.ID && channel.Permissions&db_enums.CommunityPermAdmin == 0 {
			current, err := db_helpers.GetChannelMemberPerm(channel.ID, community.ID, actor.Profile.ID, tx)
			if err != nil {
				return err
			}
			if current.DeniedPerms&^body.DeniedPerms != 0 {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
		}
		old, err := db_helpers.GetChannelMemberPerm(channel.ID, community.ID, target.ProfileID, tx)
		if err != nil {
			return err
		}
		oldAllowed, oldDenied := uint64(old.AllowedPerms), uint64(old.DeniedPerms)
		details.OldAllowedPerms, details.OldDeniedPerms = &oldAllowed, &oldDenied
		if clear {
			return logged(db_helpers.DeleteChannelMemberPerm(channel.ID, community.ID, *body.ProfileID, tx))
		}
		override := tables.CommunityChannelMemberPerm{CommunityChannelID: channel.ID, CommunityID: community.ID, ProfileID: *body.ProfileID, AllowedPerms: body.AllowedPerms, DeniedPerms: body.DeniedPerms}
		result = override
		return logged(db_helpers.SaveChannelMemberPerm(&override, tx))
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	if result == nil {
		c.Status(http.StatusNoContent)
		return
	}
	c.JSON(http.StatusOK, result)
}
