package user_profile_username

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// Motivos de um username indisponível.
const (
	usernameInvalid = "invalid" // formato
	usernameBlocked = "blocked" // nome que não pode ser usado
	usernameInUse   = "taken"   // em uso ou reservado
)

// GET /v1/user/profile/username/:username?organization_id=
// Diz, antes de salvar, se o username pode ser usado na criação do perfil ou na troca. A gravação
// confere tudo de novo: a resposta não reserva o nome.
func usernameAvailability(c *gin.Context) {
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	username := strings.TrimSpace(c.Param("username"))
	reason := ""
	// A reserva usa uma trava de transação, por isso o banco de escrita.
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		holder := db_helpers.NameHolder{UserID: user.ID}
		if orgID != nil {
			actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePermProfileEditUsername, tx)
			if err != nil {
				return err
			}
			holder = db_helpers.NameHolder{ProfileID: actor.Profile.ID}
		} else if profile, err := db_helpers.GetProfileByUser(user, tx); err != nil {
			return err
		} else if profile != nil {
			holder.ProfileID = profile.ID
		}

		switch {
		case !extra.ValidateUsername(username) || len(username) > extra.MaxUsernameLength:
			reason = usernameInvalid
		case !db_helpers.IsStaffAdmin(user) && extra.IsUsernameBlocked(username):
			reason = usernameBlocked
		default:
			available, err := db_helpers.UsernameAvailable(username, holder, tx)
			if err != nil {
				return err
			}
			if !available {
				reason = usernameInUse
			}
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	out := gin.H{"available": reason == ""}
	if reason != "" {
		out["reason"] = reason
	}
	c.JSON(http.StatusOK, out)
}
