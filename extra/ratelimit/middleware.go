package ratelimit

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"log"
	"math"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
)

type Limit struct {
	Requests int64
	Window   time.Duration
}

func PerMinute(n int64) Limit { return Limit{n, time.Minute} }
func PerHour(n int64) Limit   { return Limit{n, time.Hour} }
func PerDay(n int64) Limit    { return Limit{n, 24 * time.Hour} }

type KeyBy int

const (
	// KeyAuto: pela sessão (hash do cookie "token") se houver; senão pelo IP.
	// Com sessão, o mesmo limite também vale por IP (vezes Config.IPMultiplier), para que trocar
	// de cookie (inclusive um forjado) não dê uma cota nova.
	KeyAuto KeyBy = iota
	// KeyIP: sempre pelo IP. Para rotas usadas sem login (registro, login, captcha).
	KeyIP
	// KeyParam: pelo valor do parâmetro de rota Rule.Param (ex.: webhooks, que chegam de IPs compartilhados).
	KeyParam
	// KeyParamIP: pelo par parâmetro + IP. Para rotas em que o parâmetro não é segredo e a requisição
	// só é autenticada depois do limite: um terceiro não gasta a cota de quem usa o mesmo parâmetro.
	KeyParamIP
)

type Rule struct {
	Limits []Limit
	Key    KeyBy
	Param  string
	// Bucket compartilha o contador entre rotas com o mesmo nome (ex.: curtir/descurtir).
	// Vazio: cada rota tem o seu.
	Bucket string
	// Exempt ignora os limites globais e de grupo (só vale o da própria rota).
	Exempt bool
	// IPLimits vale também por IP, somando todos os valores do parâmetro: sem ele, trocar o
	// parâmetro numa rota KeyParam/KeyParamIP daria uma cota nova.
	IPLimits []Limit
}

type Config struct {
	// Prefixo removido de c.FullPath() antes de procurar nas tabelas (ex.: "/api/v1").
	Prefix string
	// Limite total por IP, somando todas as rotas.
	GlobalIP []Limit
	// Limite total por sessão, somando todas as rotas.
	GlobalSession []Limit
	// Limites por prefixo de caminho (ex.: "/communities"), somando as rotas abaixo dele.
	// Todos os prefixos que casarem valem.
	Groups map[string][]Limit
	// Limite de cada rota, chave "MÉTODO /caminho" (caminho como registrado no gin, sem o Prefix).
	Routes map[string]Rule
	// Usados para rotas sem entrada em Routes.
	DefaultRead  Rule // GET, HEAD, OPTIONS
	DefaultWrite Rule // demais métodos
	// Folga dos limites por IP quando a requisição tem sessão (redes com NAT). Mínimo 1.
	IPMultiplier int64
	// Rotas (chave como em Routes) que o servidor do front chama sem limite quando envia FRONT_SECRET
	// no cabeçalho FrontHeader. Só vale para GET.
	Front map[string]bool
}

// FrontHeader leva o segredo compartilhado com o servidor do front.
const FrontHeader = "X-Hauz-Front"

// Segredo mais curto que isto é ignorado.
const minFrontSecret = 32

type groupEntry struct {
	prefix string
	limits []Limit
}

// Middleware aplica a Config. Registre com group.Use antes das rotas do grupo.
// RATELIMIT_DISABLED=true desliga tudo (desenvolvimento/testes).
func Middleware(cfg Config) gin.HandlerFunc {
	if os.Getenv("RATELIMIT_DISABLED") == "true" {
		log.Println("Aviso: ratelimit desativado (RATELIMIT_DISABLED=true).")
		return func(c *gin.Context) { c.Next() }
	}
	if cfg.IPMultiplier < 1 {
		cfg.IPMultiplier = 1
	}
	groups := make([]groupEntry, 0, len(cfg.Groups))
	for p, l := range cfg.Groups {
		groups = append(groups, groupEntry{p, l})
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].prefix < groups[j].prefix })

	secret := []byte(os.Getenv("FRONT_SECRET"))
	if len(secret) > 0 && len(secret) < minFrontSecret {
		log.Printf("Aviso: FRONT_SECRET ignorado (precisa de ao menos %d caracteres).", minFrontSecret)
		secret = nil
	}

	return func(c *gin.Context) {
		full := c.FullPath()
		if full == "" { // rota inexistente: o 404 do gin responde
			c.Next()
			return
		}
		path := strings.TrimPrefix(full, cfg.Prefix)
		method := c.Request.Method
		routeKey := method + " " + path

		// Todas as visitas de prévia de link saem do IP do front: contariam como um único cliente.
		if method == http.MethodGet && len(secret) > 0 && cfg.Front[routeKey] &&
			subtle.ConstantTimeCompare([]byte(c.GetHeader(FrontHeader)), secret) == 1 {
			c.Next()
			return
		}

		rule, ok := cfg.Routes[routeKey]
		if !ok {
			rule = cfg.DefaultWrite
			if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions {
				rule = cfg.DefaultRead
			}
		}

		ip := "ip:" + c.ClientIP()
		session := sessionKey(c)

		var checks []check
		add := func(name, who string, limits []Limit, mult int64) {
			for _, l := range limits {
				checks = append(checks, check{
					key:    name + "|" + who,
					limit:  l.Requests * mult,
					window: l.Window.Milliseconds(),
				})
			}
		}
		// Por sessão, e também por IP com folga; sem sessão, só por IP.
		addAuto := func(name string, limits []Limit) {
			if session != "" {
				add(name, session, limits, 1)
				add(name, ip, limits, cfg.IPMultiplier)
			} else {
				add(name, ip, limits, 1)
			}
		}

		// Limites da rota primeiro: são os mais apertados, e o Retry-After fica mais útil.
		bucket := rule.Bucket
		if bucket == "" {
			bucket = routeKey
		}
		bucket = "r:" + bucket
		switch rule.Key {
		case KeyIP:
			add(bucket, ip, rule.Limits, 1)
		case KeyParam:
			add(bucket, "p:"+c.Param(rule.Param), rule.Limits, 1)
		case KeyParamIP:
			add(bucket, "p:"+c.Param(rule.Param)+"|"+ip, rule.Limits, 1)
		default:
			addAuto(bucket, rule.Limits)
		}
		add(bucket+":ip", ip, rule.IPLimits, 1)

		if !rule.Exempt {
			for _, g := range groups {
				if path == g.prefix || strings.HasPrefix(path, g.prefix+"/") {
					addAuto("g:"+g.prefix, g.limits)
				}
			}
			if session != "" {
				add("global", session, cfg.GlobalSession, 1)
			}
			add("global", ip, cfg.GlobalIP, 1)
		}

		res := allow(checks)
		if !res.blocked {
			c.Next()
			return
		}
		endAt := time.Now().Add(res.retry)
		c.Header("Retry-After", strconv.FormatInt(int64(math.Ceil(res.retry.Seconds())), 10))
		c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
			"code":      api_errors.Ratelimited,
			"end_at":    endAt.UnixMilli(),
			"timestamp": extra.GetTime(),
		})
	}
}

// sessionKey identifica a sessão pelo hash do cookie, sem consultar o banco. Assim ninguém
// consegue gastar a cota de outra pessoa sem ter o token dela.
func sessionKey(c *gin.Context) string {
	cookie, err := c.Cookie("token")
	if err != nil || cookie == "" {
		// App: o limite é individual por token de app.
		cookie, err = c.Cookie("Authorization")
		if err != nil || cookie == "" {
			cookie = c.GetHeader("Authorization")
		}
	}
	if cookie == "" || len(cookie) > 512 {
		return ""
	}
	sum := sha256.Sum256([]byte(cookie))
	return "s:" + hex.EncodeToString(sum[:16])
}

// Audit avisa no log sobre rotas sem limite próprio (usando o padrão) e entradas da tabela que
// não correspondem a nenhuma rota (provavelmente um caminho que mudou).
func Audit(cfg Config, routes gin.RoutesInfo) {
	seen := map[string]bool{}
	for _, r := range routes {
		key := r.Method + " " + strings.TrimPrefix(r.Path, cfg.Prefix)
		seen[key] = true
		if _, ok := cfg.Routes[key]; !ok && strings.HasPrefix(r.Path, cfg.Prefix) {
			log.Println("Aviso: ratelimit padrão em", key)
		}
	}
	for key := range cfg.Routes {
		if !seen[key] {
			log.Println("Aviso: ratelimit configurado para rota inexistente:", key)
		}
	}
}
