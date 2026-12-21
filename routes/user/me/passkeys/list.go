package user_me_passkeys

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /v1/user/me/passkeys
func listPasskeys(c *gin.Context) {
	result := []gin.H{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}

		passkeys, err := db_helpers.ListUserPasskeys(user.ID, tx)
		if err != nil {
			return err
		}
		sessions, err := db_helpers.ListPasskeySessions(user.ID, tx)
		if err != nil {
			return err
		}
		for _, p := range passkeys {
			ps := []gin.H{}
			for _, s := range sessions {
				if s.PasskeyID != nil && *s.PasskeyID == p.ID {
					ps = append(ps, gin.H{"id": s.ID, "user_agent": s.UserAgent, "user_ip": s.SessionIP, "created_at": s.CreatedAt, "last_used": s.LastUsed, "expires_at": s.ExpiresAt})
				}
			}
			result = append(result, gin.H{"id": p.ID, "name": p.Name, "created_at": p.CreatedAt, "last_used_at": p.LastUsedAt, "sessions": ps})
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}
