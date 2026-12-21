package routes

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
)

// Campos do pedido que a telemetria usa. O resto do corpo é ignorado.
type trackedRequest struct {
	OrganizationID *uint64               `json:"organization_id"`
	ParentID       *uint64               `json:"parent_id"`
	Community      *string               `json:"community"`
	Type           db_enums.PostLikeType `json:"type"`
}

type tracker func(c *gin.Context, profileID uint64, req trackedRequest, tx *gorm.DB) error

const prefix = "/api/v1"

// trackedRoutes diz o que cada rota ensina sobre o gosto de quem a usa.
var trackedRoutes = map[string]tracker{
	"GET /posts/:id":          onPost(viewOf(db_helpers.InterestPostOpen)),
	"GET /posts/:id/comments": onPost(viewOf(db_helpers.InterestCommentsOpen)),
	"POST /posts/:id/like":    onPost(like),
	"PATCH /posts/:id/like":   onPost(like),
	"DELETE /posts/:id/like":  onPost(undo(db_helpers.InterestLike, db_helpers.InterestDislike)),
	"POST /posts/:id/repost":  onPost(add(db_helpers.InterestRepost)),
	"POST /posts/:id/quote":   onPost(add(db_helpers.InterestQuote)),

	"POST /posts/:id/polls/:fragment-id/vote": onPost(set(db_helpers.InterestPollVote)),
	"POST /events/:id/attendees":              onEvent(set(db_helpers.InterestEventAttend)),
	"DELETE /events/:id/attendees":            onEvent(undo(db_helpers.InterestEventAttend)),

	"POST /posts": onCreatePost,

	"GET /profiles/:username":           onProfile(viewOf(db_helpers.InterestProfileView)),
	"POST /profiles/:username/follow":   onProfile(set(db_helpers.InterestFollow)),
	"DELETE /profiles/:username/follow": onProfile(undo(db_helpers.InterestFollow)),
	"POST /profiles/:username/block":    onProfile(block),
	"DELETE /profiles/:username/block":  onProfile(undo(db_helpers.InterestBlock)),
	"POST /profiles/:username/report":   onProfile(set(db_helpers.InterestProfileReport)),
	"POST /posts/:id/report":            onPost(set(db_helpers.InterestPostReport)),

	"POST /profiles/:username/best-friend":                 onProfile(set(db_helpers.InterestBestFriend)),
	"DELETE /profiles/:username/best-friend":               onProfile(undo(db_helpers.InterestBestFriend)),
	"POST /profiles/:username/acknowledgments":             onProfile(add(db_helpers.InterestAck)),
	"POST /profiles/:username/acknowledgments/:id/comment": onProfile(add(db_helpers.InterestAckComment)),

	"GET /communities/:name":                   onCommunity(viewOf(db_helpers.InterestCommunityView)),
	"GET /communities/:name/feed":              onCommunity(viewOf(db_helpers.InterestCommunityView)),
	"GET /communities/:name/channels/:id/feed": onCommunity(viewOf(db_helpers.InterestCommunityView)),
	"POST /communities/:name":                  onCommunity(set(db_helpers.InterestCommunityJoin)),
	"POST /communities/:name/events":           onCommunity(add(db_helpers.InterestCommunityPost)),
	"POST /communities/:name/join":             onCommunity(set(db_helpers.InterestCommunityJoin)),
	"POST /communities/:name/leave":            onCommunity(undo(db_helpers.InterestCommunityJoin)),

	"DELETE /user/profile/history":          forgetViews,
	"DELETE /user/profile/history/:post_id": forgetViews,
}

// telemetry registra, depois da resposta de sucesso, os sinais de interesse do perfil pessoal.
// Ações como organização não contam.
// Falhas só vão para o log: nunca mudam a resposta.
func telemetry(c *gin.Context) {
	path := c.FullPath()
	if len(path) < len(prefix) {
		c.Next()
		return
	}
	track := trackedRoutes[c.Request.Method+" "+path[len(prefix):]]
	if track == nil {
		c.Next()
		return
	}

	// O corpo é lido antes, porque a rota o consome.
	var req trackedRequest
	if c.Request.Body != nil && c.Request.Method != http.MethodGet {
		raw, err := io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(io.MultiReader(bytes.NewReader(raw), c.Request.Body))
		if err == nil {
			// Corpo inválido é problema da rota, que responde o erro.
			_ = json.NewDecoder(bytes.NewReader(raw)).Decode(&req)
		}
	}

	c.Next()

	if c.Writer.Status() >= 300 || req.OrganizationID != nil || c.Query("organization_id") != "" {
		return
	}
	conn := db.GetWriteDB()
	user, err := db_helpers.GetAuthedUserFromContext(c, conn)
	if err != nil || user == nil || user.ID == 0 || user.ProfileID == nil {
		return
	}
	// As flags de privacidade são conferidas na hora de gravar (db/helpers/interests.go).
	if err := track(c, *user.ProfileID, req, conn); err != nil {
		log.Println("telemetria:", err)
	}
}

type action func(e tables.InterestEvent, req trackedRequest, tx *gorm.DB) error

func viewOf(kind string) action {
	return func(e tables.InterestEvent, _ trackedRequest, tx *gorm.DB) error {
		e.Kind = kind
		return db_helpers.RecordInterestView(e, tx)
	}
}

func set(kind string) action {
	return func(e tables.InterestEvent, _ trackedRequest, tx *gorm.DB) error {
		e.Kind = kind
		return db_helpers.SetInterest(e, tx)
	}
}

func add(kind string) action {
	return func(e tables.InterestEvent, _ trackedRequest, tx *gorm.DB) error {
		e.Kind = kind
		return db_helpers.AddInterest(e, tx)
	}
}

func undo(kinds ...string) action {
	return func(e tables.InterestEvent, _ trackedRequest, tx *gorm.DB) error {
		return db_helpers.RemoveInterest(e, tx, kinds...)
	}
}

func like(e tables.InterestEvent, req trackedRequest, tx *gorm.DB) error {
	e.Kind = db_helpers.InterestLike
	if req.Type == db_enums.PostLikeType("DOWNVOTE") {
		e.Kind = db_helpers.InterestDislike
	}
	return db_helpers.SetInterest(e, tx, db_helpers.InterestLike, db_helpers.InterestDislike)
}

// block apaga o interesse no perfil e deixa só o sinal negativo do bloqueio.
func block(e tables.InterestEvent, _ trackedRequest, tx *gorm.DB) error {
	if err := db_helpers.ForgetInterestAuthor(e.ProfileID, *e.AuthorID, tx); err != nil {
		return err
	}
	e.Kind = db_helpers.InterestBlock
	return db_helpers.SetInterest(e, tx)
}

func forgetViews(c *gin.Context, profileID uint64, _ trackedRequest, tx *gorm.DB) error {
	var postID uint64
	if raw := c.Param("post_id"); raw != "" {
		id, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return err
		}
		postID = id
	}
	if err := db_helpers.ForgetTelemetryPosts(profileID, postID, tx); err != nil {
		return err
	}
	return db_helpers.ForgetInterestViews(profileID, postID, tx)
}

// postEvent monta o sinal sobre uma postagem. Interagir com a própria postagem não conta.
func postEvent(profileID, postID uint64, req trackedRequest, do action, tx *gorm.DB) error {
	post, err := db_helpers.GetPostStub(postID, tx)
	if err != nil {
		return err
	}
	if post.ID == 0 || post.ProfileID == profileID {
		return nil
	}
	return do(tables.InterestEvent{ProfileID: profileID, PostID: &post.ID, AuthorID: &post.ProfileID, CommunityID: post.CommunityID}, req, tx)
}

func onPost(do action) tracker {
	return func(c *gin.Context, profileID uint64, req trackedRequest, tx *gorm.DB) error {
		postID, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil {
			return err
		}
		return postEvent(profileID, postID, req, do, tx)
	}
}

// onEvent: nas rotas de eventos o ":id" é o do fragmento.
func onEvent(do action) tracker {
	return func(c *gin.Context, profileID uint64, req trackedRequest, tx *gorm.DB) error {
		fragment, err := db_helpers.GetFragmentStub(c.Param("id"), tx)
		if err != nil {
			return err
		}
		return postEvent(profileID, fragment.PostID, req, do, tx)
	}
}

// onCreatePost: só interessa onde a pessoa comenta ou publica, nunca o que ela escreveu.
func onCreatePost(c *gin.Context, profileID uint64, req trackedRequest, tx *gorm.DB) error {
	if req.ParentID != nil {
		return postEvent(profileID, *req.ParentID, req, add(db_helpers.InterestComment), tx)
	}
	if req.Community == nil {
		return nil
	}
	community, err := db_helpers.GetCommunityByName(*req.Community, tx)
	if err != nil || community == nil {
		return err
	}
	return add(db_helpers.InterestCommunityPost)(tables.InterestEvent{ProfileID: profileID, CommunityID: &community.ID}, req, tx)
}

func onProfile(do action) tracker {
	return func(c *gin.Context, profileID uint64, req trackedRequest, tx *gorm.DB) error {
		target, err := db_helpers.GetProfileByUsername(c.Param("username"), tx)
		if err != nil || target == nil || target.ID == profileID {
			return err
		}
		return do(tables.InterestEvent{ProfileID: profileID, AuthorID: &target.ID}, req, tx)
	}
}

func onCommunity(do action) tracker {
	return func(c *gin.Context, profileID uint64, req trackedRequest, tx *gorm.DB) error {
		community, err := db_helpers.GetCommunityByName(c.Param("name"), tx)
		if err != nil || community == nil {
			return err
		}
		return do(tables.InterestEvent{ProfileID: profileID, CommunityID: &community.ID}, req, tx)
	}
}
