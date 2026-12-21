// Package moderation_guard reúne o que as rotas de /moderation (em qualquer subpasta) compartilham.
package guard

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

const (
	TargetNotFound = 1001
	AboveYou       = 1002 // O alvo tem cargo igual ou acima do seu
	InvalidState   = 1003 // Já resolvida, já removida, já revogada, ...
)

type ReasonBody struct {
	Reason string `json:"reason" binding:"required,max=500"`
}

var RoleLabels = map[uint64]string{1: "MEMBER", 2: "MODERATOR", 3: "ADMIN", 4: "OWNER"}

// RequireStaff exige conta logada com cargo de plataforma maior ou igual a min.
func RequireStaff(c *gin.Context, tx *gorm.DB, min db_enums.UserRole) (*tables.User, error) {
	user, err := shared.AuthUser(c, tx)
	if err != nil {
		return nil, err
	}
	if user.Role < uint64(min) {
		return nil, shared.Err(http.StatusForbidden, api_errors.NoPlatformPerm)
	}
	return user, nil
}

// TargetUser resolve o username para a conta, exigindo que ela esteja abaixo de actor.
func TargetUser(actor *tables.User, username string, tx *gorm.DB) (*tables.User, *tables.Profile, error) {
	profile, err := db_helpers.GetProfileByUsername(username, tx)
	if err != nil {
		return nil, nil, err
	}
	if profile == nil {
		return nil, nil, shared.Err(http.StatusNotFound, TargetNotFound)
	}
	user, err := db_helpers.GetUserByProfile(*profile, tx)
	if err != nil {
		return nil, nil, err
	}
	if user == nil {
		return nil, nil, shared.Err(http.StatusNotFound, TargetNotFound)
	}
	if user.Role >= actor.Role {
		return nil, nil, shared.Err(http.StatusForbidden, AboveYou)
	}
	return user, profile, nil
}

func Audit(tx *gorm.DB, authorID uint64, action string, details tables.AuditDetails) error {
	return db_helpers.PlatformAudit(tx, authorID, action, details)
}

// UserRow é uma conta como o Admin a vê nas listas.
type UserRow = db_helpers.UserRow

const BannedSQL = db_helpers.BannedSQL

func UserRowJSON(u UserRow) gin.H {
	return gin.H{"id": u.ID, "username": u.Username, "email": u.Email, "email_verified": u.EmailVerified, "otp_enabled": u.OTPEnabled,
		"role": RoleLabels[u.Role], "created_at": u.CreatedAt, "banned": u.Banned}
}

func EscapeLike(s string) string { return db_helpers.EscapeLike(s) }
