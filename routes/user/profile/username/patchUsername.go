package user_profile_username

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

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
	usernameWrongPassword = 1001
	usernameTaken         = 1002
	usernameNeedsPasskey  = 1003 // A conta não tem passkey cadastrada
	usernameWeeklyLimit   = 1004

	// Máximo de trocas de username por perfil em 7 dias.
	maxUsernameChangesPerWeek = 4

	actionUsernameCaptcha = "profile.username.captcha"
	actionUsernameChange  = "profile.username.change"
)

type usernameBody struct {
	extra.OptionalOrg
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,max=1024"`
}

type usernamePayload struct {
	UserID         uint64  `json:"user_id"`
	OrganizationID *uint64 `json:"organization_id,omitempty"`
	Username       string  `json:"username"`
}

// PATCH /v1/user/profile/username
// Confirma a senha da conta, depois captcha (erro 2, se ativo) e passkey (erro 3). Em organização a troca fica
// no log de auditoria. No máximo 4 trocas por semana em cada perfil.
func patchUsername(c *gin.Context) {
	var body usernameBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	username := strings.TrimSpace(body.Username)
	if !extra.ValidateUsername(username) || utf8.RuneCountInString(username) > 21 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		if valid, err := extra.PasswordVerify(body.Password, user.Password); err != nil || !valid {
			return shared.Err(http.StatusUnauthorized, usernameWrongPassword)
		}
		if _, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePermProfileEditUsername, tx); err != nil {
			return err
		}
		n, err := db_helpers.CountUserPasskeys(user.ID, tx)
		if err != nil {
			return err
		}
		if n == 0 {
			return shared.Err(http.StatusForbidden, usernameNeedsPasskey)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	user, err := authedUser(c)
	if err != nil || user == nil {
		shared.Fail(c, http.StatusUnauthorized, api_errors.NeedsLogin)
		return
	}
	// A senha não vai para o Redis: só o que é preciso para concluir.
	shared.WithCaptcha(c, actionUsernameCaptcha, usernamePayload{UserID: user.ID, OrganizationID: body.OrganizationID, Username: username})
}

func authedUser(c *gin.Context) (*tables.User, error) {
	var out *tables.User
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		var err error
		out, err = db_helpers.GetAuthedUserFromContext(c, tx)
		return err
	})
	return out, err
}

func init() {
	// Depois do captcha: pede a passkey, na mesma conta logada.
	pending.Register(actionUsernameCaptcha, func(c *gin.Context, raw json.RawMessage, _ pending.Verified) {
		var p usernamePayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		user, err := authedUser(c)
		if err != nil || user == nil || user.ID != p.UserID {
			shared.Fail(c, http.StatusUnauthorized, api_errors.NeedsLogin)
			return
		}
		shared.WithPasskeyOnly(c, user, true, db.GetWriteDB(), actionUsernameChange, usernameNeedsPasskey, p)
	})

	// Depois da passkey: troca o username.
	pending.Register(actionUsernameChange, func(c *gin.Context, raw json.RawMessage, v pending.Verified) {
		var p usernamePayload
		if !shared.LoadPayload(c, raw, &p) {
			return
		}
		if v.Method != pending.MethodPasskey {
			shared.Fail(c, http.StatusForbidden, api_errors.Forbidden)
			return
		}
		var updated *tables.Profile
		err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
			user, err := db_helpers.GetUserByID(p.UserID, tx)
			if err != nil {
				return err
			}
			if user == nil {
				return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
			}
			actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, p.OrganizationID, db_enums.OrganizationRolePermProfileEditUsername, tx)
			if err != nil {
				return err
			}
			profile := actor.Profile
			lc := strings.ToLower(p.Username)
			if !db_helpers.IsStaffAdmin(user) && extra.IsUsernameBlocked(p.Username) {
				return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
			}
			// Trava o perfil: duas trocas ao mesmo tempo não furam o limite.
			recent, err := db_helpers.CountRecentUsernameChanges(profile.ID, time.Now().UTC().AddDate(0, 0, -7), tx)
			if err != nil {
				return err
			}
			if recent >= maxUsernameChangesPerWeek {
				return shared.Err(http.StatusTooManyRequests, usernameWeeklyLimit)
			}
			if lc != profile.LcUsername {
				other, err := db_helpers.GetProfileByUsername(lc, tx)
				if err != nil {
					return err
				}
				if other != nil && other.ID != profile.ID {
					return shared.Err(http.StatusConflict, usernameTaken)
				}
				holder := db_helpers.NameHolder{ProfileID: profile.ID}
				if actor.Organization == nil {
					holder.UserID = user.ID
				}
				reserved, err := db_helpers.UsernameReserved(lc, holder, tx)
				if err != nil {
					return err
				}
				if reserved {
					return shared.Err(http.StatusConflict, usernameTaken)
				}
				if err := db_helpers.ReserveUsername(profile.LcUsername, holder, tx); err != nil {
					return err
				}
			}
			updates := map[string]any{"username": p.Username, "lc_username": lc}
			// O selo vale para o nome que foi conferido: mudou o username, precisa verificar de novo.
			if lc != profile.LcUsername && !db_helpers.IsStaffAdmin(user) {
				updates["verification"] = db_enums.VerificationNone
			}
			duplicate, err := db_helpers.ChangeProfileUsername(profile.ID, updates, &tables.UsernameChange{ProfileID: profile.ID, UserID: user.ID, OldUsername: profile.Username, NewUsername: p.Username, CreatedAt: time.Now().UTC()}, tx)
			if duplicate {
				return shared.Err(http.StatusConflict, usernameTaken)
			}
			if err != nil {
				return err
			}
			if actor.Organization != nil {
				old := profile.Username
				if err := db_helpers.OrganizationAudit(tx, actor.Organization.ID, user.ID, db_enums.OrganizationAuditUsernameChanged, tables.AuditDetails{Name: &p.Username, OldName: &old}); err != nil {
					return err
				}
			}
			updated, err = db_helpers.GetProfileByID(profile.ID, tx)
			if err != nil || updated == nil {
				return shared.Err(http.StatusInternalServerError, api_errors.ServerError)
			}
			return nil
		})
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		c.JSON(http.StatusOK, updated)
	})
}
