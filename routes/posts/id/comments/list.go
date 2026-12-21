package post_id_comments_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /posts/:id/comments?page=0&limit=20&organization_id=
// Lista os comentários (postagens com parent_id = id), primeiro os do autor da postagem e os que ele respondeu,
// cada um com a linha de respostas até a última dele em "thread".
func listComments(c *gin.Context) {
	postID, ok := shared.ParamID(c, "id", api_errors.InvalidPost)
	if !ok {
		return
	}
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	page, limit := shared.Page(c)

	var visible interface{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			// Visitante: só se o post for público, com os 5 comentários mais votados (saldo positivo).
			if post, err := db_helpers.GetPostByIDAndProfile(postID, nil, tx); err != nil || post == nil {
				return shared.Err(http.StatusNotFound, api_errors.InvalidPost)
			}
			top, err := db_helpers.TopPositiveComments(postID, nil, tx)
			visible = top
			return err
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}

		post, err := db_helpers.GetPostByIDAndProfile(postID, actor.Profile, tx)
		if be := db_helpers.BlockedByAuthorErr(err); be != nil {
			return be
		}
		if err != nil || post == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidPost)
		}

		var comments []tables.Post
		comments, err = db_helpers.ListPostComments(postID, post.ProfileID, page, limit, tx)
		if err != nil {
			return err
		}
		shown := db_helpers.FilterVisiblePosts(comments, actor.Profile, tx)
		for i := range shown {
			if err := db_helpers.AttachAuthorLine(&shown[i], post.ProfileID, actor.Profile, tx); err != nil {
				return err
			}
		}
		visible = shown
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, visible)
}
