package apps_routes_group

import (
	"context"
	"strconv"
	"strings"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared/realtime"
)

// Flags de evento do gateway: o app escolhe, para todas as suas comunidades, o que quer receber.
const (
	gatewayEventPost    uint64 = 1 << iota // POST_CREATED: postagem nova na comunidade
	gatewayEventComment                    // COMMENT_CREATED: comentário novo na comunidade
	gatewayEventsAll    = gatewayEventPost | gatewayEventComment
)

// Flags de notificação: cada tipo de aviso tem a sua. O app só recebe os avisos das flags que pediu
// com {"type":"subscribe_notifications","events":N}; sem isso, nenhuma notificação é enviada.
var gatewayNotificationFlags = map[db_enums.NotificationType]uint64{}

func init() {
	for i, t := range []db_enums.NotificationType{
		db_enums.NotificationFollow, db_enums.NotificationOrganizationInvite, db_enums.NotificationFollowRequest,
		db_enums.NotificationAcknowledgment, db_enums.NotificationEventReminder, db_enums.NotificationEventStarted,
		db_enums.NotificationEventUpdated, db_enums.NotificationInviteReceived, db_enums.NotificationComment,
		db_enums.NotificationMention, db_enums.NotificationLike, db_enums.NotificationRepost, db_enums.NotificationQuote,
		db_enums.NotificationPollVote, db_enums.NotificationFollowAccepted, db_enums.NotificationBestFriend,
		db_enums.NotificationAcknowledgmentApproved, db_enums.NotificationAcknowledgmentComment,
		db_enums.NotificationEventAttendee, db_enums.NotificationOrganizationMember,
		db_enums.NotificationOrganizationMembership, db_enums.NotificationCommunityMember,
		db_enums.NotificationCommunityRequest, db_enums.NotificationCommunityRole,
		db_enums.NotificationCommunityModeration, db_enums.NotificationPollEnded, db_enums.NotificationInviteUsed,
		db_enums.NotificationModeration,
	} {
		gatewayNotificationFlags[t] = 1 << uint(i)
	}
}

// gatewayNotificationsAll junta todas as flags de notificação.
func gatewayNotificationsAll() uint64 {
	var all uint64
	for _, f := range gatewayNotificationFlags {
		all |= f
	}
	return all
}

// maxGatewayCommunities: comunidades acompanhadas por socket (o teto de comunidades de um app verificado).
const maxGatewayCommunities = 130

// Códigos de erro das mensagens "error" do gateway.
const (
	gatewayErrInvalid = 1 // Mensagem ou flags inválidas
	gatewayErrLimit   = 4 // Conexões demais
)

// gatewayCommand é o que o app envia: {"type":"subscribe_posts","events":3}.
type gatewayCommand struct {
	Type      string `json:"type"`
	Events    uint64 `json:"events"`
}

type gatewayMessage struct {
	Type         string               `json:"type"` // ready, notification, unread, subscribed, unsubscribed, post ou error
	Notification *tables.Notification `json:"notification,omitempty"`
	Community    string               `json:"community,omitempty"`
	Scope        string               `json:"scope,omitempty"` // notifications, nas respostas dos avisos
	Events       *uint64              `json:"events,omitempty"`
	Event        string               `json:"event,omitempty"` // POST_CREATED ou COMMENT_CREATED
	Post         *tables.Post         `json:"post,omitempty"`
	Code         int                  `json:"code,omitempty"`
	Reason       string               `json:"reason,omitempty"`
}

// postSignal é um aviso do canal de postagens de uma comunidade; closed marca o fim do canal (o hub o fechou).
type postSignal struct {
	communityID uint64
	source      chan string
	payload     string
	closed      bool
}

// parsePostPayload lê "post_id:kind" e devolve o id, a flag e o nome do evento.
func parsePostPayload(payload string) (uint64, uint64, string, bool) {
	rawID, kind, _ := strings.Cut(payload, ":")
	id, err := strconv.ParseUint(rawID, 10, 64)
	if err != nil || id == 0 {
		return 0, 0, "", false
	}
	switch kind {
	case "post":
		return id, gatewayEventPost, "POST_CREATED", true
	case "comment":
		return id, gatewayEventComment, "COMMENT_CREATED", true
	}
	return 0, 0, "", false
}

// gatewaySub é a inscrição de um socket nas postagens de uma comunidade.
type gatewaySub struct {
	name   string
	events uint64
	topic  realtime.Topic
	source chan string
}

// handleGatewayCommand aplica um comando do app. Devolve false se o socket deve fechar.
func handleGatewayCommand(ctx context.Context, cmd gatewayCommand, profileID uint64, notifications, postEvents *uint64, subs map[uint64]*gatewaySub, signals chan<- postSignal, send func(gatewayMessage) bool) bool {
	fail := func(code int) bool {
		return send(gatewayMessage{Type: "error", Code: code})
	}
	switch cmd.Type {
	case "subscribe_notifications":
		if cmd.Events&^gatewayNotificationsAll() != 0 {
			return fail(gatewayErrInvalid)
		}
		*notifications = cmd.Events
		return send(gatewayMessage{Type: "subscribed", Scope: "notifications", Events: &cmd.Events})
	case "subscribe_posts":
		if cmd.Events&^gatewayEventsAll != 0 {
			return fail(gatewayErrInvalid)
		}
		*postEvents = cmd.Events
		if ok, err := syncGatewayCommunities(ctx, profileID, *postEvents, subs, signals, send); err != nil || !ok {
			return false
		}
		return send(gatewayMessage{Type: "subscribed", Scope: "posts", Events: &cmd.Events})
	}
	return fail(gatewayErrInvalid)
}

// syncGatewayCommunities alinha as inscrições do socket com as comunidades onde o app está instalado:
// entra nas novas, sai das desinstaladas (avisando com "uninstalled") e aplica as flags atuais.
// Devolve false se o socket deve fechar.
func syncGatewayCommunities(ctx context.Context, profileID, postEvents uint64, subs map[uint64]*gatewaySub, signals chan<- postSignal, send func(gatewayMessage) bool) (bool, error) {
	installed := []tables.Community{}
	if postEvents != 0 {
		var err error
		if installed, err = db_helpers.ListAppInstalledCommunities(profileID, db.GetReadDB()); err != nil {
			return false, err
		}
	}
	keep := map[uint64]bool{}
	for _, community := range installed {
		keep[community.ID] = true
		if existing := subs[community.ID]; existing != nil {
			existing.events = postEvents
			continue
		}
		topic := realtime.Topic{Channel: db.PostsChannel, ID: community.ID}
		source, ok := realtime.Subscribe(ctx, topic, profileID, (db_helpers.MaxAppGatewaySessions+1)*maxGatewayCommunities)
		if !ok {
			if !send(gatewayMessage{Type: "error", Code: gatewayErrLimit, Community: community.Name}) {
				return false, nil
			}
			continue
		}
		subs[community.ID] = &gatewaySub{name: community.Name, events: postEvents, topic: topic, source: source}
		go func(id uint64) {
			for payload := range source {
				select {
				case signals <- postSignal{communityID: id, source: source, payload: payload}:
				case <-ctx.Done():
					return
				}
			}
			select {
			case signals <- postSignal{communityID: id, source: source, closed: true}:
			case <-ctx.Done():
			}
		}(community.ID)
	}
	for id, sub := range subs {
		if keep[id] {
			continue
		}
		realtime.Unsubscribe(sub.topic, sub.source)
		delete(subs, id)
		if postEvents != 0 && !send(gatewayMessage{Type: "unsubscribed", Community: sub.name, Reason: "uninstalled"}) {
			return false, nil
		}
	}
	return true, nil
}
