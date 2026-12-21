package profiles_username_route_group

import (
	"net/http"

	profiles_username_common "hauz.dev/api/routes/profiles/username/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /profiles/:username/posts?type=all|post|comment&scope=all|profile|community&sort=new|popular|views|top|worst|comments&page=0&limit=20
// Perfil privado só mostra o conteúdo a quem o segue (ou ao próprio dono).
func listProfilePosts(c *gin.Context) {
	username := c.Param("username")
	page, limit := shared.Page(c)
	kind := c.DefaultQuery("type", "all")
	if kind != "all" && kind != "post" && kind != "comment" {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	scope := c.DefaultQuery("scope", "all")
	if scope != "all" && scope != "profile" && scope != "community" {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	sortKey := c.DefaultQuery("sort", "new")
	if !db_helpers.ValidProfilePostSort(sortKey) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var posts []tables.Post
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			// Visitante: só as 5 mais votadas de perfis públicos.
			target, err := db_helpers.GetProfileByUsername(username, tx)
			if err != nil {
				return err
			}
			if target == nil {
				return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
			}
			if ok, err := db_helpers.CanSeeProfileContent(target, 0, tx); err != nil {
				return err
			} else if !ok {
				return shared.Err(http.StatusForbidden, profiles_username_common.RelationHidden)
			}
			if posts, err = db_helpers.TopPublicProfilePosts(target, kind, scope, tx); err != nil {
				return err
			}
			return db_helpers.AttachCommentAncestors(posts, nil, tx)
		}
		viewer, err := db_helpers.GetProfileByUser(user, tx)
		if err != nil {
			return err
		}
		var viewerID uint64
		if viewer != nil {
			viewerID = viewer.ID
		}
		target, err := db_helpers.GetProfileByUsername(username, tx)
		if err != nil {
			return err
		}
		if target == nil {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
		if viewerID != 0 && !db_helpers.IsStaffAdmin(user) {
			blocked, err := db_helpers.HasBlocked(target.ID, viewerID, tx)
			if err != nil {
				return err
			}
			if blocked {
				return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
			}
		}
		visible, err := db_helpers.CanSeeProfileContent(target, viewerID, tx)
		if err != nil {
			return err
		}
		if !visible {
			return shared.Err(http.StatusForbidden, profiles_username_common.RelationHidden)
		}

		// O filtro de visibilidade roda depois do SQL; paginar no SQL esvaziaria a página quando os
		// primeiros itens estão ocultos. Varre em blocos e pagina só sobre os itens visíveis.
		skip := page * limit
		posts = []tables.Post{}
		const maxScan = 2000
		for scanned := 0; scanned < maxScan && len(posts) < limit; scanned += limit {
			chunk, err := db_helpers.ListProfilePostsChunk(target.ID, kind, scope, sortKey, scanned, limit, tx)
			if err != nil {
				return err
			}
			if len(chunk) == 0 {
				break
			}
			for _, p := range db_helpers.FilterVisiblePosts(chunk, viewer, tx) {
				if skip > 0 {
					skip--
					continue
				}
				if len(posts) < limit {
					posts = append(posts, p)
				}
			}
			if len(chunk) < limit {
				break
			}
		}
		return db_helpers.AttachCommentAncestors(posts, viewer, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, posts)
}
