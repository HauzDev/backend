package user_me_invites_id

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared"
)

const (
	inviteNotFound    = 1001
	inviteUnavailable = 1002 // já usado ou revogado
	inviteNoCode      = 1003 // não há código válido para revogar
)

// ownInvite trava o convite do usuário logado até o fim da transação.
func ownInvite(c *gin.Context, tx *gorm.DB, id uint64) (*tables.Invite, error) {
	user, err := shared.AuthUser(c, tx)
	if err != nil {
		return nil, err
	}
	invitePtr, err := db_helpers.LockOwnInvite(id, user.ID, tx)
	if err != nil {
		return nil, err
	}
	invite := *invitePtr
	if invite.ID == 0 {
		return nil, shared.Err(http.StatusNotFound, inviteNotFound)
	}
	if invite.UsedByID != nil || invite.RevokedAt != nil {
		return nil, shared.Err(http.StatusConflict, inviteUnavailable)
	}
	return &invite, nil
}
