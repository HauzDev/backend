package routes

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

const maxBody = 1 << 20

const githubWebhookPath = "/api/v1/user/profile/github-integration/:id"

type orgContext struct {
	OrganizationID *uint64 `json:"organization_id"`
	Community      *string `json:"community"`
	ParentID       *uint64 `json:"parent_id"`
	ChannelID      *uint64 `json:"channel_id"`
}

// restrictOrgCommunities aplica a segregação de membros de organização: agindo com organization_id, um
// membro restrito só alcança as comunidades liberadas para ele. Fica num único lugar para valer também
// para rotas novas abaixo de /communities/:name, /posts/:id e /events/:id.
func restrictOrgCommunities(c *gin.Context) {
	// O webhook não age como organização e aceita corpos maiores (limitados pela própria rota).
	if c.FullPath() == githubWebhookPath {
		c.Next()
		return
	}
	var body orgContext
	if c.Request.Body != nil && c.Request.Method != http.MethodGet && !uploadRoutes[c.FullPath()] {
		raw, err := io.ReadAll(io.LimitReader(c.Request.Body, maxBody+1))
		if err != nil || len(raw) > maxBody {
			shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
			c.Abort()
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(raw))
		// Mesmo decoder das rotas (primeiro valor JSON). Se o corpo for inválido, a própria rota recusa.
		_ = json.NewDecoder(bytes.NewReader(raw)).Decode(&body)
	}

	orgs := []uint64{}
	if body.OrganizationID != nil {
		orgs = append(orgs, *body.OrganizationID)
	}
	if id, err := strconv.ParseUint(c.Query("organization_id"), 10, 64); err == nil {
		orgs = append(orgs, id)
	}
	if len(orgs) == 0 {
		c.Next()
		return
	}

	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil || user == nil {
			return nil // A rota responde o erro de login.
		}
		if db_helpers.IsStaffAdmin(user) {
			return nil
		}
		for _, orgID := range orgs {
			access, err := db_helpers.GetOrgAccess(orgID, user.ID, tx)
			if err != nil {
				return err
			}
			if !access.Restricted() {
				continue
			}
			communities, channels, err := targetCommunities(c, body, tx)
			if err != nil {
				return err
			}
			for _, id := range communities {
				if !access.Communities.Can(id) {
					return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
				}
			}
			for _, id := range channels {
				if !access.Channels.Can(id) {
					return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
				}
			}
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		c.Abort()
		return
	}
	c.Next()
}

// targetCommunities descobre quais comunidades e canais a requisição alcança.
func targetCommunities(c *gin.Context, body orgContext, tx *gorm.DB) ([]uint64, []uint64, error) {
	ids, chans := []uint64{}, []uint64{}
	byName := func(name string) error {
		found, err := db_helpers.CommunityIDsByName(name, tx)
		ids = append(ids, found...)
		return err
	}
	// Comunidade da postagem e também a da postagem citada/repostada por ela.
	byPost := func(id uint64) error {
		communities, channels, err := db_helpers.PostCommunityTargets(id, tx)
		ids, chans = append(ids, communities...), append(chans, channels...)
		return err
	}

	path := strings.TrimPrefix(c.FullPath(), "/api/v1")
	param, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var err error
	switch {
	case strings.HasPrefix(path, "/communities/:name"):
		err = byName(c.Param("name"))
		if err == nil && param != 0 && strings.HasPrefix(path, "/communities/:name/channels/:id") {
			chans = append(chans, param)
		}
	case strings.HasPrefix(path, "/posts/:id") && param != 0:
		err = byPost(param)
	case strings.HasPrefix(path, "/events/:id") && param != 0:
		var communities, channels []uint64
		communities, channels, err = db_helpers.EventCommunityTargets(param, tx)
		ids, chans = append(ids, communities...), append(chans, channels...)
	}
	if err != nil {
		return nil, nil, err
	}
	// Destino informado no corpo: toda rota que publica ou move algo para outro lugar.
	switch path {
	case "/posts", "/posts/:id/repost", "/posts/:id/quote":
		if body.Community != nil {
			if err := byName(*body.Community); err != nil {
				return nil, nil, err
			}
		}
		if body.ChannelID != nil {
			chans = append(chans, *body.ChannelID)
		}
		if path == "/posts" && body.ParentID != nil {
			if err := byPost(*body.ParentID); err != nil {
				return nil, nil, err
			}
		}
	case "/communities/:name/events": // canal onde o evento é anunciado
		if body.ChannelID != nil {
			chans = append(chans, *body.ChannelID)
		}
	case "/communities/:name/channels", "/communities/:name/channels/:id": // categoria de destino
		if body.ParentID != nil {
			chans = append(chans, *body.ParentID)
		}
	case "/communities/:name/rules", "/communities/:name/rules/accept", "/communities/:name/sidebar":
		// Canal informado na query (leitura) ou no corpo (escrita).
		if id, err := strconv.ParseUint(c.Query("channel_id"), 10, 64); err == nil && id != 0 {
			chans = append(chans, id)
		}
		if body.ChannelID != nil && *body.ChannelID != 0 {
			chans = append(chans, *body.ChannelID)
		}
	}
	return ids, chans, nil
}
