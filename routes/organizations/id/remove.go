package organizations_id_routes_group

import (
	"encoding/json"
	"net/http"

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

// DELETE /organizations/:id {password} (só quem tem o cargo de dono)
// Pede a senha, depois o captcha (erro 2) e, se a conta tiver OTP ou passkey, o segundo fator (erro 3).
// A organização ainda é dona de comunidades: apague-as antes.
const (
	ownsCommunities = 1001
	wrongPassword   = 1002
	hasApps         = 1003 // A organização ainda tem apps: apague-os antes
)

const (
	actionOrgDeleteCaptcha = "organizations.delete_captcha" // payload: orgDeletePayload
	actionOrgDelete        = "organizations.delete"         // payload: orgDeletePayload
)

type orgDeletePayload struct {
	UserID uint64 `json:"user_id"`
	OrgID  uint64 `json:"org_id"`
}

func remove(c *gin.Context) {
	orgID, ok := shared.ParamID(c, "id", api_errors.InvalidOrganization)
	if !ok {
		return
	}
	var body struct {
		Password string `json:"password" binding:"required,max=1024"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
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
		if valid, err := extra.PasswordVerify(body.Password, user.Password); err != nil || !valid {
			return shared.Err(http.StatusUnauthorized, wrongPassword)
		}
		if err := checkCanDelete(orgID, user, tx); err != nil {
			return err
		}
		authed = user
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	shared.WithCaptcha(c, actionOrgDeleteCaptcha, orgDeletePayload{UserID: authed.ID, OrgID: orgID})
}

// checkCanDelete confere existência e permissão (admin da plataforma ou dono, e organização não suspensa).
func checkCanDelete(orgID uint64, user *tables.User, tx *gorm.DB) error {
	org, err := db_helpers.GetOrganizationByID(orgID, tx)
	if err != nil {
		return err
	}
	if org == nil {
		return shared.Err(http.StatusNotFound, api_errors.InvalidOrganization)
	}
	if db_helpers.IsStaffAdmin(user) {
		return nil
	}
	if org.IsSuspended() {
		return shared.Err(http.StatusForbidden, api_errors.Suspended)
	}
	isOwner, err := db_helpers.IsOrganizationOwner(org.ID, user.ID, tx)
	if err != nil {
		return err
	}
	if !isOwner {
		return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
	}
	if apps, err := db_helpers.CountOrganizationApps(org.ID, tx); err != nil {
		return err
	} else if apps > 0 {
		return shared.Err(http.StatusConflict, hasApps)
	}
	return nil
}

func init() {
	// Depois do captcha: revalida a sessão e a permissão e pede o segundo fator.
	pending.Register(actionOrgDeleteCaptcha, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p orgDeletePayload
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
			if err := checkCanDelete(p.OrgID, user, tx); err != nil {
				return err
			}
			authed = user
			return nil
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		shared.WithSecondFactor(c, authed, true, db.GetWriteDB(), actionOrgDelete, p)
	})

	pending.Register(actionOrgDelete, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p orgDeletePayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			user, err := db_helpers.GetUserByID(p.UserID, tx)
			if err != nil {
				return err
			}
			if err := checkCanDelete(p.OrgID, user, tx); err != nil {
				return err
			}
			org, err := db_helpers.GetOrganizationByID(p.OrgID, tx)
			if err != nil {
				return err
			}
			// O perfil é apagado junto: a comunidade ficaria sem ninguém para administrar.
			owned, err := db_helpers.CountCommunitiesOwnedBy(org.ProfileID, tx)
			if err != nil {
				return err
			}
			if owned > 0 {
				return shared.Err(http.StatusConflict, ownsCommunities)
			}
			if apps, err := db_helpers.CountOrganizationApps(org.ID, tx); err != nil {
				return err
			} else if apps > 0 {
				return shared.Err(http.StatusConflict, hasApps)
			}
			if err := db_helpers.DeleteOrganization(org, tx); err != nil {
				return err
			}
			// Depois da organização, que referencia o perfil (ON DELETE RESTRICT).
			if err := db_helpers.DeleteProfile(org.ProfileID, tx); err != nil {
				return err
			}
			// A auditoria da organização some junto com ela; este registro fica na da plataforma.
			return db_helpers.PlatformAudit(tx, user.ID, "organization_deleted", tables.AuditDetails{TargetOrganizationID: &org.ID})
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})
}
