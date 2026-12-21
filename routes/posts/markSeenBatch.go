package post_routes_group

import (
	"net/http"
	"strconv"

	posts_common "hauz.dev/api/routes/posts/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

const maxSeenBatch = 100

// POST /posts/seen {post_ids: ["1", "2"]} (até 100; IDs como texto ou número)
// Postagens inexistentes ou que você não pode ver são ignoradas.
func markSeenBatch(c *gin.Context) {
	var body struct {
		PostIDs        []any   `json:"post_ids"`
		OrganizationID *uint64 `json:"organization_id"`
	}
	ids, valid := []uint64{}, true
	if c.Request.Body != nil {
		decoder := posts_common.NewNumberDecoder(c.Request.Body)
		valid = decoder.Decode(&body) == nil && len(body.PostIDs) > 0 && len(body.PostIDs) <= maxSeenBatch
	}
	used := map[uint64]bool{}
	for _, raw := range body.PostIDs {
		id, err := strconv.ParseUint(posts_common.IDText(raw), 10, 64)
		if err != nil || id == 0 {
			valid = false
			break
		}
		if !used[id] {
			used[id] = true
			ids = append(ids, id)
		}
	}
	if !valid {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		profile, err := shared.ActingProfile(c, body.OrganizationID, tx)
		if err != nil {
			return err
		}
		visible := make([]uint64, 0, len(ids))
		for _, id := range ids {
			exists, err := db_helpers.PostExistsNotDeleted(id, tx)
			if err != nil {
				return err
			}
			if !exists {
				continue
			}
			if post, err := db_helpers.GetPostByIDAndProfile(id, profile, tx); err == nil && post != nil {
				visible = append(visible, id)
			}
		}
		return db_helpers.MarkPostsSeen(profile.ID, visible, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
