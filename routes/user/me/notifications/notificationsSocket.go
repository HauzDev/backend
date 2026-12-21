package user_me_notifications

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
	"hauz.dev/api/routes/shared/realtime"
)

// socketCheckInterval: de quanto em quanto tempo o socket faz ping e confere a sessão.
var socketCheckInterval = 30 * time.Second

// maxSocketsPerProfile limita as conexões abertas por perfil nesta instância.
const maxSocketsPerProfile = 30

const socketUnauthorized = websocket.StatusCode(4001) // A sessão ou o acesso deixou de valer

type socketMessage struct {
	Type         string               `json:"type"` // ready, notification ou unread
	Notification *tables.Notification `json:"notification,omitempty"`
	Unread       int64                `json:"unread"`
}

// socketProfile confere o login (e o acesso à organização) e devolve o perfil que recebe os avisos.
func socketProfile(c *gin.Context, orgID *uint64, tx *gorm.DB) (uint64, error) {
	user, err := db_helpers.GetAuthedUserFromContext(c, tx)
	if err != nil {
		return 0, err
	}
	if user == nil || user.ID == 0 {
		return 0, shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
	}
	actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePerm(0), tx)
	if err != nil {
		return 0, err
	}
	return actor.Profile.ID, nil
}

// GET /v1/user/me/notifications/ws?organization_id= (WebSocket)
// O login é o cookie de sessão. O servidor só envia; o cliente não precisa mandar nada.
func notificationsSocket(c *gin.Context) {
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}
	profileID, err := socketProfile(c, orgID, db.GetReadDB())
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
	// CloseRead responde pings e cancela o contexto quando o cliente desconecta.
	ctx := conn.CloseRead(c.Request.Context())

	topic := realtime.Topic{Channel: db.NotificationsChannel, ID: profileID}
	events, ok := realtime.Subscribe(ctx, topic, profileID, maxSocketsPerProfile)
	if !ok {
		conn.Close(websocket.StatusTryAgainLater, "conexões demais")
		return
	}
	// Presença: online enquanto houver socket aberto.
	touch := func() { _ = db_helpers.TouchPresence(profileID, db.GetWriteDB()) }
	touch()
	defer func() {
		realtime.Unsubscribe(topic, events)
		if !realtime.Connected(topic) {
			_ = db_helpers.DropPresence(profileID, db.GetWriteDB())
		}
	}()

	send := func(message socketMessage) bool {
		unread, err := db_helpers.CountUnreadNotificationsReadDB(profileID)
		if err != nil {
			return false
		}
		message.Unread = unread
		writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		return wsjson.Write(writeCtx, conn, message) == nil
	}
	// Logout, sessão revogada, suspensão ou saída da organização encerram o socket.
	allowed := func() bool {
		current, err := socketProfile(c, orgID, db.GetReadDB())
		if err != nil || current != profileID {
			conn.Close(socketUnauthorized, "sessão encerrada")
			return false
		}
		return true
	}

	if !send(socketMessage{Type: "ready"}) {
		return
	}
	ticker := time.NewTicker(socketCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !allowed() {
				return
			}
			touch()
			pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			err := conn.Ping(pingCtx)
			cancel()
			if err != nil {
				return
			}
		case payload, open := <-events:
			if !open {
				conn.Close(websocket.StatusTryAgainLater, "reconecte")
				return
			}
			if !allowed() {
				return
			}
			id, err := strconv.ParseUint(payload, 10, 64)
			if err != nil {
				continue
			}
			message := socketMessage{Type: "unread"}
			if id != 0 {
				nP, err := db_helpers.GetNotificationWithActor(id, profileID, db.GetReadDB())
				if err != nil {
					return
				}
				n := *nP
				if n.ID == 0 {
					continue
				}
				// Sem o contexto o aviso ainda vale: melhor entregar do que derrubar o socket.
				if err := db_helpers.AttachNotificationContext([]*tables.Notification{&n}, db.GetReadDB()); err != nil {
					log.Println("notificação: falha ao montar o contexto:", err)
				}
				message = socketMessage{Type: "notification", Notification: &n}
			}
			if !send(message) {
				return
			}
		}
	}
}
