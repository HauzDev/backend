package communities_name_routes_group

import (
	"encoding/json"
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
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/routes/shared"
)

const (
	actionCommunityTransferCaptcha = "communities.transfer_captcha" // payload: ownerActionPayload
	actionCommunityTransfer        = "communities.transfer"         // payload: ownerActionPayload
)

// POST /communities/:name/transfer {password, username, organization_id?} (só quem tem o cargo de dono)
// Passa o cargo de dono para outro membro ativo. Pede a senha, depois o captcha (erro 2) e, se a conta
// tiver OTP ou passkey, o segundo fator (erro 3).
func transferCommunity(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var body struct {
		extra.OptionalOrg
		Password string `json:"password" binding:"required,max=1024"`
		Username string `json:"username" binding:"required,max=64"`
	}
	if !extra.ValidateCommunityName(name) || c.ShouldBindJSON(&body) != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	newOwner := strings.TrimSpace(body.Username)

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
		if _, err := checkTransfer(user, name, body.OrganizationID, newOwner, tx); err != nil {
			return err
		}
		authed = user
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	shared.WithCaptcha(c, actionCommunityTransferCaptcha, ownerActionPayload{UserID: authed.ID, Name: name, OrganizationID: body.OrganizationID, NewOwner: newOwner})
}

// checkTransfer confere o dono e o novo dono (outro membro ativo). Devolve o perfil do novo dono.
func checkTransfer(user *tables.User, name string, orgID *uint64, newOwner string, tx *gorm.DB) (*tables.Profile, error) {
	community, actor, err := loadOwnedCommunity(user, name, orgID, false, tx)
	if err != nil {
		return nil, err
	}
	target, err := db_helpers.GetProfileByUsername(newOwner, tx)
	if err != nil {
		return nil, err
	}
	if target == nil || target.ID == actor.ID {
		return nil, shared.Err(http.StatusBadRequest, invalidNewOwner)
	}
	// App não pode ser dono de comunidade.
	isApp, err := db_helpers.IsAppProfile(target.ID, tx)
	if err != nil {
		return nil, err
	}
	if isApp {
		return nil, shared.Err(http.StatusBadRequest, invalidNewOwner)
	}
	member, err := db_helpers.GetCommunityMemberByProfile(community, target, tx)
	if err != nil {
		return nil, err
	}
	if member == nil || member.Status != db_enums.CommunityMemberStatusTypeActive {
		return nil, shared.Err(http.StatusBadRequest, invalidNewOwner)
	}
	return target, nil
}

func init() {
	// Depois do captcha: revalida a sessão, o dono e o novo dono e pede o segundo fator.
	pending.Register(actionCommunityTransferCaptcha, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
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
			if _, err := checkTransfer(user, p.Name, p.OrganizationID, p.NewOwner, tx); err != nil {
				return err
			}
			authed = user
			return nil
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		shared.WithSecondFactor(c, authed, true, db.GetWriteDB(), actionCommunityTransfer, p)
	})

	pending.Register(actionCommunityTransfer, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p ownerActionPayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			user, err := db_helpers.GetUserByID(p.UserID, tx)
			if err != nil {
				return err
			}
			target, err := checkTransfer(user, p.Name, p.OrganizationID, p.NewOwner, tx)
			if err != nil {
				return err
			}
			community, err := db_helpers.GetCommunityByName(p.Name, tx)
			if err != nil {
				return err
			}
			if err := db_helpers.TransferCommunityOwnership(community, target.ID, tx); err != nil {
				return err
			}
			db_helpers.TryNotify(target.ID, db_enums.NotificationCommunityRole, nil, nil, tables.NotificationDetails{CommunityName: community.Name, Action: "ownership_transferred", Title: "Dono"}, tx)
			return db_helpers.CommunityAudit(tx, community.ID, user.ID, db_enums.CommunityAuditOwnershipTransferred, tables.AuditDetails{TargetProfileID: &target.ID, TargetUsername: target.Username})
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	})
}
