package user_profile_history

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared"
)

type historyItem struct {
	SeenAt time.Time   `json:"seen_at"`
	Post   tables.Post `json:"post"`
}

// GET /user/profile/history?page=0&limit=20&organization_id= (do visto mais recente para o mais antigo)
func listHistory(c *gin.Context) {
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	page, limit := shared.Page(c)
	items := []historyItem{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		profile, err := shared.ActingProfile(c, orgID, tx)
		if err != nil {
			return err
		}
		rows, err := db_helpers.ListProfileHistory(profile.ID, page, limit, tx)
		if err != nil {
			return err
		}
		for _, row := range rows {
			// Some do histórico o que você não pode mais ver (bloqueio, privacidade, ...).
			post, err := db_helpers.GetPostByIDAndProfile(row.PostID, profile, tx)
			if err != nil || post == nil {
				continue
			}
			post.Seen = true
			items = append(items, historyItem{SeenAt: row.At, Post: *post})
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}
