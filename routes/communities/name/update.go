package communities_name_routes_group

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

type updateCommunityBody struct {
	extra.OptionalOrg
	Name        *string                           `json:"name"`
	Description *string                           `json:"description"`
	Visibility  *db_enums.CommunityVisibilityType `json:"visibility" binding:"omitempty,oneof=PUBLIC AUTHED PRIVATE"`
}

const maxCommunityDescription = 700

// PATCH /communities/:name
// A descrição exige Gerenciar comunidade; nome e visibilidade exigem Admin.
func updateCommunity(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var body updateCommunityBody
	if c.ShouldBindJSON(&body) != nil || !extra.ValidateCommunityName(name) ||
		(body.Name == nil && body.Description == nil && body.Visibility == nil) ||
		(body.Name != nil && !extra.ValidateCommunityName(*body.Name)) ||
		(body.Description != nil && len(*body.Description) > maxCommunityDescription) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	// Colide com GET /communities/search: ninguém pode usar, nem Admin.
	if body.Name != nil && strings.EqualFold(*body.Name, "search") {
		shared.Fail(c, http.StatusForbidden, createCommunityNameUsedCode)
		return
	}

	var community *tables.Community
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
		community, err = db_helpers.GetCommunityByName(name, tx)
		if err != nil {
			return err
		}
		if community == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		staff, err := db_helpers.IsStaffProfile(actor.Profile.ID, tx)
		if err != nil {
			return err
		}
		if community.IsSuspended() && !staff {
			return shared.Err(http.StatusForbidden, api_errors.Suspended)
		}

		// Só conta o que de fato muda: reenviar o valor atual não exige permissão nem gera auditoria.
		updates := map[string]any{}
		var details tables.AuditDetails
		required := db_enums.CommunityPermManage
		if body.Name != nil && *body.Name != community.Name {
			required = db_enums.CommunityPermAdmin
			old := community.Name
			details.Name, details.OldName = body.Name, &old
			updates["name"], updates["lc_name"] = *body.Name, strings.ToLower(*body.Name)
		}
		if body.Visibility != nil && *body.Visibility != community.Visibility {
			required = db_enums.CommunityPermAdmin
			visibility, old := string(*body.Visibility), string(community.Visibility)
			details.Visibility, details.OldVisibility = &visibility, &old
			updates["visibility"] = *body.Visibility
		}
		if body.Description != nil && *body.Description != community.Description {
			old := community.Description
			details.Description, details.OldDescription = body.Description, &old
			updates["description"] = *body.Description
		}
		if !db_helpers.ProfileHasCommunityPermission(actor.Profile, community, required, tx) {
			return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
		}
		if len(updates) == 0 {
			return nil
		}

		// Trocar só maiúsculas e minúsculas mantém o mesmo nome reservado.
		if body.Name != nil && !strings.EqualFold(*body.Name, community.Name) {
			if !db_helpers.IsStaffAdmin(user) && extra.IsCommunityNameBlocked(*body.Name) {
				return shared.Err(http.StatusForbidden, createCommunityNameUsedCode)
			}
			existing, err := db_helpers.GetCommunityByName(*body.Name, tx)
			if err != nil {
				return err
			}
			if existing != nil {
				return shared.Err(http.StatusForbidden, createCommunityNameUsedCode)
			}
		}

		// Deixando de ser privada, entrar não pede mais aprovação: os pedidos pendentes são aceitos.
		if details.OldVisibility != nil && community.Visibility == db_enums.CommunityVisibilityTypePrivate {
			err := db_helpers.AcceptPendingCommunityMembers(community.ID, tx)
			if err != nil {
				return err
			}
		}
		if err := db_helpers.UpdateCommunity(community, updates, tx); err != nil {
			return err
		}
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, db_enums.CommunityAuditUpdated, details)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, community)
}
