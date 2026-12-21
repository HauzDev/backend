// Package ratelimit limita requisições com janela deslizante aproximada (sliding window counter):
// cada contador guarda a janela atual e a anterior, e a contagem estimada é
// anterior * (fração da janela anterior que ainda está dentro dos últimos W) + atual.
// Isso evita a rajada dupla na virada da janela que um contador fixo permite.
//
// Os contadores ficam no Redis (compartilhados entre instâncias). Se o Redis falhar, cada
// instância passa a contar em memória até ele voltar.
package ratelimit

import (
	"context"
	"log"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"

	"hauz.dev/api/extra"
)

// check é um limite a conferir: o contador `key` não pode passar de `limit` dentro de `window`.
type check struct {
	key    string
	limit  int64
	window int64 // ms
}

// result descreve o primeiro limite estourado (blocked=false quando tudo passou).
type result struct {
	blocked bool
	retry   time.Duration
}

// Confere todos os limites; só incrementa os contadores se todos passarem, para uma requisição
// bloqueada não gastar a cota dos outros limites.
// KEYS: pares (atual, anterior). ARGV: agora_ms, depois (limite, janela_ms) por par.
var allowScript = redis.NewScript(`
local now = tonumber(ARGV[1])
local n = #KEYS / 2
for i = 1, n do
  local limit = tonumber(ARGV[2*i])
  local win = tonumber(ARGV[2*i+1])
  local c = tonumber(redis.call('GET', KEYS[2*i-1]) or '0')
  local p = tonumber(redis.call('GET', KEYS[2*i]) or '0')
  local el = now % win
  if p * (win - el) / win + c + 1 > limit then
    return {i, c, p}
  end
end
for i = 1, n do
  local win = tonumber(ARGV[2*i+1])
  local c = redis.call('INCR', KEYS[2*i-1])
  if c == 1 then redis.call('PEXPIRE', KEYS[2*i-1], win * 2) end
end
return {0, 0, 0}
`)

const (
	redisTimeout = 250 * time.Millisecond
	// Depois de uma falha do Redis, conta em memória por este tempo antes de tentar de novo,
	// para não somar o timeout a toda requisição enquanto ele estiver fora do ar.
	redisCooldown = 5 * time.Second
)

var redisDownUntil atomic.Int64 // unix ms

func allow(checks []check) result {
	if len(checks) == 0 {
		return result{}
	}
	now := time.Now().UnixMilli()
	if now < redisDownUntil.Load() {
		return mem.allow(now, checks)
	}
	res, err := allowRedis(now, checks)
	if err != nil {
		redisDownUntil.Store(now + redisCooldown.Milliseconds())
		logRedisFailure(err)
		return mem.allow(now, checks)
	}
	return res
}

func windowKeys(c check, now int64) (curr, prev string) {
	idx := now / c.window
	base := "rl:" + c.key + ":" + strconv.FormatInt(c.window/1000, 10) + ":"
	return base + strconv.FormatInt(idx, 10), base + strconv.FormatInt(idx-1, 10)
}

func allowRedis(now int64, checks []check) (result, error) {
	keys := make([]string, 0, len(checks)*2)
	args := make([]interface{}, 0, 1+len(checks)*2)
	args = append(args, now)
	for _, c := range checks {
		curr, prev := windowKeys(c, now)
		keys = append(keys, curr, prev)
		args = append(args, c.limit, c.window)
	}
	ctx, cancel := context.WithTimeout(context.Background(), redisTimeout)
	defer cancel()
	out, err := allowScript.Run(ctx, extra.Redis(), keys, args...).Int64Slice()
	if err != nil {
		return result{}, err
	}
	if len(out) != 3 || out[0] == 0 {
		return result{}, nil
	}
	c := checks[out[0]-1]
	return result{blocked: true, retry: retryAfter(now, c, out[1], out[2])}, nil
}

// retryAfter calcula quanto falta para caber mais uma requisição, supondo que nenhuma outra chegue.
func retryAfter(now int64, c check, curr, prev int64) time.Duration {
	win := float64(c.window)
	el := float64(now % c.window)
	room := float64(c.limit - 1) // a estimativa precisa cair para limit-1 para caber +1
	var ms float64
	if float64(curr) <= room {
		// Ainda nesta janela, quando o peso da janela anterior cair o bastante.
		if prev > 0 {
			ms = win - el - (room-float64(curr))*win/float64(prev)
		}
	} else {
		// Só na próxima janela, quando a atual (que vira a anterior) pesar menos.
		ms = win - el + win*(1-room/float64(curr))
	}
	if ms < 1 {
		ms = 1
	}
	return time.Duration(ms) * time.Millisecond
}

var (
	lastRedisLog   time.Time
	lastRedisLogMu sync.Mutex
)

func logRedisFailure(err error) {
	lastRedisLogMu.Lock()
	defer lastRedisLogMu.Unlock()
	if time.Since(lastRedisLog) < time.Minute {
		return
	}
	lastRedisLog = time.Now()
	log.Println("Aviso: ratelimit sem Redis, contando em memória:", err)
}

// memStore é o fallback local, com o mesmo algoritmo do script.
type memStore struct {
	mu     sync.Mutex
	counts map[string]int64
	once   sync.Once
}

var mem = &memStore{counts: map[string]int64{}}

func (m *memStore) allow(now int64, checks []check) result {
	m.once.Do(func() { go m.cleanup() })
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range checks {
		curr, prev := windowKeys(c, now)
		cv, pv := m.counts[curr], m.counts[prev]
		el := now % c.window
		if float64(pv)*float64(c.window-el)/float64(c.window)+float64(cv)+1 > float64(c.limit) {
			return result{blocked: true, retry: retryAfter(now, c, cv, pv)}
		}
	}
	for _, c := range checks {
		curr, _ := windowKeys(c, now)
		m.counts[curr]++
	}
	return result{}
}

// cleanup apaga contadores de janelas que já não entram na conta (mais velhas que a anterior).
func (m *memStore) cleanup() {
	for range time.Tick(time.Minute) {
		now := time.Now().UnixMilli()
		m.mu.Lock()
		for k := range m.counts {
			if expiredKey(k, now) {
				delete(m.counts, k)
			}
		}
		m.mu.Unlock()
	}
}

// expiredKey lê janela e índice do fim da chave ("...:<janela_s>:<idx>").
func expiredKey(k string, now int64) bool {
	j := len(k) - 1
	for j >= 0 && k[j] != ':' {
		j--
	}
	i := j - 1
	for i >= 0 && k[i] != ':' {
		i--
	}
	if i < 0 {
		return true
	}
	winS, err1 := strconv.ParseInt(k[i+1:j], 10, 64)
	idx, err2 := strconv.ParseInt(k[j+1:], 10, 64)
	if err1 != nil || err2 != nil || winS <= 0 {
		return true
	}
	return idx < now/(winS*1000)-1
}
