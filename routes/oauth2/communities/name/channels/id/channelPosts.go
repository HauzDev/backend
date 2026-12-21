package oauth2_communities_name_channels_id_routes_group

import (
	"net/http"

	oauth2common "hauz.dev/api/routes/oauth2/common"

	"github.com/gin-gonic/gin"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// GET /v1/oauth2/communities/:name/channels/:id/posts?page=&limit=
// Mais novas primeiro. A postagem citada ou respondida vem só como parent_id.
func channelPosts(c *gin.Context) {
	tx := db.GetReadDB()
	t, ok := oauth2common.Bearer(c, db_helpers.ScopeCommunities, tx)
	if !ok {
		return
	}
	channelID, ok := shared.ParamID(c, "id", api_errors.InvalidCommunity)
	if !ok {
		return
	}
	list, err := oauth2common.MemberCommunities(t.UserID, c.Param("name"), tx)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	found := false
	if len(list) == 1 {
		forums, err := oauth2common.PublicForums(&list[0], tx)
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		for _, ch := range forums {
			found = found || ch.ID == channelID
		}
	}
	// Mesma resposta para o que não existe e para o que o app não pode ver.
	if !found {
		shared.Fail(c, http.StatusNotFound, api_errors.InvalidCommunity)
		return
	}
	page, limit := shared.Page(c)
	posts := []tables.Post{}
	posts, err = db_helpers.ListChannelPosts(list[0].ID, channelID, page, limit, tx)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	// O acesso à comunidade e ao canal já foi conferido. Falta esconder organizações suspensas e os
	// resultados de enquetes. (FilterVisiblePosts não serve: nega comunidades só para logados a quem
	// não é membro.)
	out := make([]tables.Post, 0, len(posts))
	for i := range posts {
		suspended, err := db_helpers.OrganizationSuspendedByProfile(posts[i].ProfileID, tx)
		if err != nil {
			shared.FailErr(c, err)
			return
		}
		if suspended {
			continue
		}
		db_helpers.ApplyPollVisibility(&posts[i], oauth2common.StrangerID, tx)
		out = append(out, posts[i])
	}
	c.JSON(http.StatusOK, out)
}
