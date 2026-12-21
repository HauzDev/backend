// Package realtime distribui os avisos do Postgres (LISTEN/NOTIFY) entre os WebSockets desta instância.
package realtime

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/jackc/pgx/v5"
)

// Topic é o que um socket acompanha: um perfil (notificações) ou uma comunidade.
type Topic struct {
	Channel string // Canal do LISTEN
	ID      uint64
}

type subscription struct {
	topic Topic
	owner uint64 // Perfil que abriu o socket, para o limite de conexões
}

// hub: cada canal recebe o resto do payload e é fechado quando o socket precisa reconectar.
type hub struct {
	mu        sync.Mutex
	subs      map[Topic]map[chan string]subscription
	owners    map[[2]any]int
	listening chan struct{} // Fechado enquanto o LISTEN está ativo
}

var shared = &hub{subs: map[Topic]map[chan string]subscription{}, owners: map[[2]any]int{}, listening: make(chan struct{})}

var startListener sync.Once

// Subscribe só devolve o canal depois que o LISTEN está ativo, para nenhum aviso se perder.
// max limita os sockets que o mesmo perfil (owner) tem abertos no canal do LISTEN.
func Subscribe(ctx context.Context, topic Topic, owner uint64, max int) (chan string, bool) {
	h := shared
	startListener.Do(func() { go h.listen(os.Getenv("DATABASE_URL")) })
	for {
		h.mu.Lock()
		ready := h.listening
		select {
		case <-ready:
			defer h.mu.Unlock()
			key := [2]any{topic.Channel, owner}
			if h.owners[key] >= max {
				return nil, false
			}
			h.owners[key]++
			ch := make(chan string, 64)
			if h.subs[topic] == nil {
				h.subs[topic] = map[chan string]subscription{}
			}
			h.subs[topic][ch] = subscription{topic, owner}
			return ch, true
		default:
			h.mu.Unlock()
		}
		select {
		case <-ready:
		case <-ctx.Done():
			return nil, false
		}
	}
}

func Unsubscribe(topic Topic, ch chan string) {
	shared.mu.Lock()
	defer shared.mu.Unlock()
	shared.drop(topic, ch)
}

// Connected informa se o tópico ainda tem socket nesta instância.
func Connected(topic Topic) bool {
	shared.mu.Lock()
	defer shared.mu.Unlock()
	return len(shared.subs[topic]) > 0
}

// drop exige h.mu travado.
func (h *hub) drop(topic Topic, ch chan string) {
	sub, ok := h.subs[topic][ch]
	if !ok {
		return
	}
	key := [2]any{topic.Channel, sub.owner}
	if h.owners[key]--; h.owners[key] <= 0 {
		delete(h.owners, key)
	}
	delete(h.subs[topic], ch)
	close(ch)
	if len(h.subs[topic]) == 0 {
		delete(h.subs, topic)
	}
}

func (h *hub) publish(topic Topic, message string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[topic] {
		select {
		case ch <- message:
		default: // Cliente lento demais: desconecta, e ele busca o que perdeu ao voltar.
			h.drop(topic, ch)
		}
	}
}

// listen mantém uma conexão própria em LISTEN e reconecta se ela cair.
func (h *hub) listen(url string) {
	ctx := context.Background()
	for {
		err := h.listenOnce(ctx, url)
		log.Println("avisos em tempo real: LISTEN caiu:", err)

		// Avisos podem ter se perdido: todos os sockets reconectam e recarregam.
		h.mu.Lock()
		select {
		case <-h.listening:
			h.listening = make(chan struct{})
		default:
		}
		for topic, subs := range h.subs {
			for ch := range subs {
				h.drop(topic, ch)
			}
		}
		h.mu.Unlock()
		time.Sleep(2 * time.Second)
	}
}

func (h *hub) listenOnce(ctx context.Context, url string) error {
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	if err := db_helpers.ListenRealtime(ctx, conn); err != nil {
		return err
	}
	h.mu.Lock()
	close(h.listening)
	h.mu.Unlock()
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return err
		}
		id, message, _ := strings.Cut(n.Payload, ":")
		if value, err := strconv.ParseUint(id, 10, 64); err == nil {
			h.publish(Topic{n.Channel, value}, message)
		}
	}
}
