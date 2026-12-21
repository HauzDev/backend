package communities_name_routes_group

import (
	"context"
	"net/http"
	"os"
	"time"

	communities_name_common "hauz.dev/api/routes/communities/name/common"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
	"hauz.dev/api/routes/shared/realtime"
)

// socketCheckInterval: de quanto em quanto tempo o socket faz ping e confere o acesso.
var socketCheckInterval = 30 * time.Second

const (
	socketUnauthorized  = websocket.StatusCode(4001) // A sessão ou o acesso deixou de valer
	maxCommunitySockets = 30                         // Por perfil, nesta instância
)

type communitySocketMessage struct {
	Type string `json:"type"`           // ready ou changed
	Kind string `json:"kind,omitempty"` // community, channels, roles, members ou presence
}

// socketViewer confere o login e o acesso à comunidade.
func socketViewer(c *gin.Context, orgID *uint64, tx *gorm.DB) (*communities_name_common.Viewer, error) {
	v, err := communities_name_common.LoadViewer(c, orgID, tx)
	if err == nil && v.Profile == nil {
		err = shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
	}
	return v, err
}

// GET /v1/communities/:name/ws?organization_id= (WebSocket)
// Avisa o que mudou na comunidade, sem os dados. O cliente não precisa mandar nada.
func communitySocket(c *gin.Context) {
	var query extra.OptionalOrg
	if c.ShouldBindQuery(&query) != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	v, err := socketViewer(c, query.OrganizationID, db.GetReadDB())
	if err != nil {
		shared.FailErr(c, err)
		return
	}

	// Só a própria origem (e a do DOMAIN): outro site não pode abrir o socket com o cookie do usuário.
	options := &websocket.AcceptOptions{}
	if domain := os.Getenv("DOMAIN"); domain != "" {
		options.OriginPatterns = []string{domain}
	}
	conn, err := websocket.Accept(c.Writer, c.Request, options)
	if err != nil {
		return // Accept já respondeu
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1024)
	ctx := conn.CloseRead(c.Request.Context())

	topic := realtime.Topic{Channel: db.CommunitiesChannel, ID: v.Community.ID}
	events, ok := realtime.Subscribe(ctx, topic, v.Profile.ID, maxCommunitySockets)
	if !ok {
		conn.Close(websocket.StatusTryAgainLater, "conexões demais")
		return
	}
	defer realtime.Unsubscribe(topic, events)

	send := func(message communitySocketMessage) bool {
		writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		return wsjson.Write(writeCtx, conn, message) == nil
	}
	if !send(communitySocketMessage{Type: "ready"}) {
		return
	}
	// O acesso é conferido no intervalo, não a cada aviso: o aviso não leva dados, e a
	// presença de uma comunidade grande multiplicaria as consultas por socket.
	ticker := time.NewTicker(socketCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			current, err := socketViewer(c, query.OrganizationID, db.GetReadDB())
			if err != nil || current.Profile.ID != v.Profile.ID || current.Community.ID != v.Community.ID {
				conn.Close(socketUnauthorized, "acesso encerrado")
				return
			}
			pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			err = conn.Ping(pingCtx)
			cancel()
			if err != nil {
				return
			}
		case kind, open := <-events:
			if !open {
				conn.Close(websocket.StatusTryAgainLater, "reconecte")
				return
			}
			if !send(communitySocketMessage{Type: "changed", Kind: kind}) {
				return
			}
		}
	}
}
