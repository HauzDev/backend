package apps_routes_group

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/gin-gonic/gin"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
	"hauz.dev/api/routes/shared/realtime"
)

var gatewayCheckInterval = 30 * time.Second

const (
	gatewayUnauthorized = websocket.StatusCode(4001) // Token trocado ou invalidado
	gatewayOverloaded   = websocket.StatusCode(4002) // Sessões demais: o token foi invalidado
)

// GET /apps/gateway (WebSocket; token do app no cookie/cabeçalho Authorization)
// Entrega os avisos do app (menções, instalação em comunidade, ...) e, se o app pedir com
// {"type":"subscribe"}, as postagens e comentários das comunidades escolhidas. Com mais de 150 sessões simultâneas o
// token é invalidado e todos os membros da organização são avisados.
func gateway(c *gin.Context) {
	token := extra.AppTokenByCtx(c)
	user, err := db_helpers.GetUserByAppToken(token, db.GetReadDB())
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	if user == nil || user.ProfileID == nil {
		shared.Fail(c, http.StatusUnauthorized, api_errors.NeedsLogin)
		return
	}
	app, err := db_helpers.GetAppByUserID(user.ID, db.GetReadDB())
	if err != nil || app == nil {
		shared.Fail(c, http.StatusUnauthorized, api_errors.NeedsLogin)
		return
	}
	profileID := *user.ProfileID

	// O token pode vir do cookie "Authorization", que o navegador envia sozinho. Sem a checagem de origem,
	// outro site do mesmo domínio abriria o socket com a sessão da vítima (cross-site WebSocket hijacking).
	// Mesmo critério dos outros sockets: só a própria origem (DOMAIN). Clientes de servidor não mandam
	// Origin e passam normalmente.
	options := &websocket.AcceptOptions{}
	if domain := os.Getenv("DOMAIN"); domain != "" {
		options.OriginPatterns = []string{domain}
	}
	conn, err := websocket.Accept(c.Writer, c.Request, options)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1024)
	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()
	// Lê os comandos do app; Read também responde aos pings e encerra o contexto quando o cliente sai.
	commands := make(chan gatewayCommand, 8)
	go func() {
		defer cancel()
		for {
			var cmd gatewayCommand
			if err := wsjson.Read(ctx, conn, &cmd); err != nil {
				if websocket.CloseStatus(err) == -1 && ctx.Err() == nil {
					// JSON inválido: avisa e continua; erro de conexão encerra.
					var syntax *json.SyntaxError
					var typeErr *json.UnmarshalTypeError
					if errors.As(err, &syntax) || errors.As(err, &typeErr) {
						select {
						case commands <- gatewayCommand{Type: "invalid"}:
							continue
						case <-ctx.Done():
						}
					}
				}
				return
			}
			select {
			case commands <- cmd:
			case <-ctx.Done():
				return
			}
		}
	}()

	var closeCode = gatewayUnauthorized
	var closeReason = "token invalidado"
	count, unregister := db_helpers.RegisterAppSocket(app.ID, func() { conn.Close(closeCode, closeReason); cancel() })
	defer unregister()
	if count > db_helpers.MaxAppGatewaySessions {
		if err := db_helpers.InvalidateAppForOverload(app, db.GetWriteDB()); err != nil {
			log.Println("app: falha ao invalidar o token:", err)
		}
		// O registro já foi esvaziado pelo DisconnectAppSockets: este socket também fecha.
		conn.Close(gatewayOverloaded, "sessões demais: token invalidado")
		return
	}

	topic := realtime.Topic{Channel: db.NotificationsChannel, ID: profileID}
	events, ok := realtime.Subscribe(ctx, topic, profileID, db_helpers.MaxAppGatewaySessions+1)
	if !ok {
		conn.Close(websocket.StatusTryAgainLater, "conexões demais")
		return
	}
	defer realtime.Unsubscribe(topic, events)

	send := func(m gatewayMessage) bool {
		writeCtx, cancelWrite := context.WithTimeout(ctx, 10*time.Second)
		defer cancelWrite()
		return wsjson.Write(writeCtx, conn, m) == nil
	}
	// Troca ou reset do token, suspensão da organização: o socket cai.
	valid := func() bool {
		if db_helpers.AppTokenStillValid(token, db.GetReadDB()) {
			return true
		}
		conn.Close(gatewayUnauthorized, "token invalidado")
		return false
	}

	if !send(gatewayMessage{Type: "ready"}) {
		return
	}

	// Postagens e comentários das comunidades que o app pediu: só chegam as flags escolhidas.
	subs := map[uint64]*gatewaySub{}
	var notifications uint64 // Flags de notificação pedidas; 0 não recebe nenhuma
	var postEvents uint64    // Flags de postagem pedidas para todas as comunidades; 0 não recebe nenhuma
	signals := make(chan postSignal, 64)
	defer func() {
		for _, sub := range subs {
			realtime.Unsubscribe(sub.topic, sub.source)
		}
	}()
	appProfile, err := db_helpers.GetProfileRow(profileID, db.GetReadDB())
	if err != nil || appProfile == nil {
		return
	}
	ticker := time.NewTicker(gatewayCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !valid() {
				return
			}
			if ok, err := syncGatewayCommunities(ctx, profileID, postEvents, subs, signals, send); err != nil || !ok {
				return
			}
			pingCtx, cancelPing := context.WithTimeout(ctx, 10*time.Second)
			err := conn.Ping(pingCtx)
			cancelPing()
			if err != nil {
				return
			}
		case cmd := <-commands:
			if !handleGatewayCommand(ctx, cmd, profileID, &notifications, &postEvents, subs, signals, send) {
				return
			}
		case sig := <-signals:
			sub := subs[sig.communityID]
			if sub == nil || sub.source != sig.source {
				continue // Inscrição já desfeita
			}
			if sig.closed {
				conn.Close(websocket.StatusTryAgainLater, "reconecte")
				return
			}
			postID, flag, name, ok := parsePostPayload(sig.payload)
			if !ok || sub.events&flag == 0 {
				continue
			}
			post, err := db_helpers.GetPostByIDAndProfile(postID, appProfile, db.GetReadDB())
			if err != nil || post == nil {
				continue // Apagada, ou o app não pode vê-la
			}
			if !send(gatewayMessage{Type: "post", Event: name, Community: sub.name, Post: post}) {
				return
			}
		case payload, open := <-events:
			if !open {
				conn.Close(websocket.StatusTryAgainLater, "reconecte")
				return
			}
			if !valid() {
				return
			}
			if notifications == 0 {
				continue
			}
			id, err := strconv.ParseUint(payload, 10, 64)
			if err != nil {
				continue
			}
			message := gatewayMessage{Type: "unread"}
			if id != 0 {
				n, err := db_helpers.GetNotificationWithActor(id, profileID, db.GetReadDB())
				if err != nil {
					return
				}
				if n.ID == 0 || notifications&gatewayNotificationFlags[n.Type] == 0 {
					continue
				}
				if err := db_helpers.AttachNotificationContext([]*tables.Notification{n}, db.GetReadDB()); err != nil {
					log.Println("app: falha ao montar o contexto:", err)
				}
				message = gatewayMessage{Type: "notification", Notification: n}
			}
			if !send(message) {
				return
			}
		}
	}
}
