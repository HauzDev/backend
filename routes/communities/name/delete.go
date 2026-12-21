package communities_name_routes_group

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

const (
	actionCommunityDeleteCaptcha = "communities.delete_captcha" // payload: ownerActionPayload
	actionCommunityDelete        = "communities.delete"         // payload: ownerActionPayload
)

// DELETE /communities/:name {password, organization_id?} (só o dono; se for uma organização, um Admin dela)
// Pede a senha, depois o captcha (erro 2) e, se a conta tiver OTP ou passkey, o segundo fator (erro 3).
func deleteCommunity(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var body struct {
		extra.OptionalOrg
		Password string `json:"password" binding:"required,max=1024"`
	}
	if !extra.ValidateCommunityName(name) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	if c.ShouldBindJSON(&body) != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var authed *tables.User
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		if err := checkPassword(body.Password, user); err != nil {
			return err
		}
		if _, _, err := loadOwnedCommunity(user, name, body.OrganizationID, true, tx); err != nil {
			return err
		}
		authed = user
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	shared.WithCaptcha(c, actionCommunityDeleteCaptcha, ownerActionPayload{UserID: authed.ID, Name: name, OrganizationID: body.OrganizationID})
}

func init() {
	// Depois do captcha: revalida a sessão e a permissão e pede o segundo fator.
	pending.Register(actionCommunityDeleteCaptcha, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p ownerActionPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		var authed *tables.User
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			user, err := db_helpers.GetAuthedUserFromContext(c, tx)
			if err != nil {
				return err
			}
			if user == nil || user.ID == 0 || user.ID != p.UserID {
				return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
			}
			if _, _, err := loadOwnedCommunity(user, p.Name, p.OrganizationID, true, tx); err != nil {
				return err
			}
			authed = user
			return nil
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		shared.WithSecondFactor(c, authed, true, db.GetWriteDB(), actionCommunityDelete, p)
	})

	pending.Register(actionCommunityDelete, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p ownerActionPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			user, err := db_helpers.GetUserByID(p.UserID, tx)
			if err != nil {
				return err
			}
			community, _, err := loadOwnedCommunity(user, p.Name, p.OrganizationID, true, tx)
			if err != nil {
				return err
			}
			if err := db_helpers.DeleteCommunity(community.ID, tx); err != nil {
				return err
			}
			// A auditoria da comunidade some junto com ela; este registro fica na da plataforma.
			return db_helpers.PlatformAudit(tx, user.ID, "community_deleted", tables.AuditDetails{TargetCommunityID: &community.ID, Name: &community.Name})
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})
}
