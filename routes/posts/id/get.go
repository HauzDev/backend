package post_id_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /posts/:id
// Num comentário, "parent" traz o pai, que traz o dele, até a raiz.
func getPostById(c *gin.Context) {
	postID, ok := shared.ParamID(c, "id", api_errors.InvalidPost)
	if !ok {
		return
	}

	var post *tables.Post
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			// Visitante: só postagem pública.
			post, err = db_helpers.GetPostByIDAndProfile(postID, nil, tx)
			if err != nil || post == nil {
				return shared.Err(http.StatusNotFound, api_errors.InvalidPost)
			}
			return db_helpers.AttachAncestors(post, nil, tx)
		}
		profile, err := db_helpers.GetProfileByUser(user, tx)
		if err != nil || profile == nil {
			return shared.Err(http.StatusForbidden, api_errors.NeedsProfile)
		}

		post, err = db_helpers.GetPostByIDAndProfile(postID, profile, tx)
		if be := db_helpers.BlockedByAuthorErr(err); be != nil {
			return be
		}
		if err != nil || post == nil {
			// Removida pela moderação: continua visível ao autor e à moderação, com a flag removed.
			if removed, rerr := db_helpers.GetRemovedPostForReview(postID, profile, tx); rerr == nil && removed != nil {
				post = removed
				return db_helpers.AttachAncestors(post, profile, tx)
			}
			return shared.Err(http.StatusNotFound, api_errors.InvalidPost)
		}
		return db_helpers.AttachAncestors(post, profile, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, post)
}
