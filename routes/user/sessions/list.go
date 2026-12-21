package user_sessions

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /user/sessions?page=0&limit=20
func list(c *gin.Context) {
	page, limit := shared.Page(c)
	result := []gin.H{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}

		sessions, err := db_helpers.ListActiveSessions(user.ID, page, limit, tx)
		if err != nil {
			return err
		}
		var currentID uint64
		if current, _ := extra.SessionByCtx(c); current != nil {
			currentID = current.Id
		}
		for _, s := range sessions {
			result = append(result, gin.H{"id": s.ID, "user_agent": s.UserAgent, "user_ip": s.SessionIP, "created_at": s.CreatedAt, "last_used": s.LastUsed, "expires_at": s.ExpiresAt, "passkey_id": s.PasskeyID, "current": s.ID == currentID})
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}
