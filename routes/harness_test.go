package routes_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/internal/testenv"
	"hauz.dev/api/routes"
)

var (
	engine  *gin.Engine
	covered sync.Map // "METHOD /rota" que respondeu com sucesso ao menos uma vez
)

func TestMain(m *testing.M) {
	testenv.Setup("routes", 7)
	engine = gin.New()
	engine.Use(gin.Recovery(), func(c *gin.Context) {
		c.Next()
		key := c.Request.Method + " " + c.FullPath()
		// Estas duas sempre pedem o segundo fator: o "sucesso" delas é o 403 com req_id.
		secondFactor := c.Writer.Status() == 403 && (key == "DELETE /api/v1/user/me/otp" || key == "POST /api/v1/user/me/otp/recovery-codes" || key == "PATCH /api/v1/user/profile/username" || key == "DELETE /api/v1/user/me/passkeys/:id")
		if c.Writer.Status() < 400 || secondFactor {
			covered.Store(key, true)
		}
	})
	gin.DefaultErrorWriter = io.Discard
	routes.RegisterRoutes(engine)

	flag.Parse()
	code := m.Run()
	// Só cobra cobertura total quando a suíte inteira rodou.
	if code == 0 && testenv.Enabled() && flag.Lookup("test.run").Value.String() == "" {
		var missing []string
		for _, r := range engine.Routes() {
			if _, ok := covered.Load(r.Method + " " + r.Path); !ok {
				missing = append(missing, r.Method+" "+r.Path)
			}
		}
		sort.Strings(missing)
		if len(missing) > 0 {
			fmt.Printf("FAIL: %d de %d rotas sem nenhuma resposta de sucesso:\n  %s\n", len(missing), len(engine.Routes()), strings.Join(missing, "\n  "))
			code = 1
		}
	}
	os.Exit(code)
}

type env struct {
	*testing.T
	db *gorm.DB
}

// setup entrega um banco limpo.
func setup(t *testing.T) env {
	t.Helper()
	return env{t, testenv.DB(t)}
}

type response struct {
	Status  int
	Raw     []byte
	JSON    any
	Cookies []*http.Cookie
	Header  http.Header
}

// Obj devolve o corpo como objeto.
func (r response) Obj() map[string]any { m, _ := r.JSON.(map[string]any); return m }

// List devolve o corpo como lista.
func (r response) List() []any { l, _ := r.JSON.([]any); return l }

// Code é o campo "code" dos erros (0 se não houver).
func (r response) Code() int {
	n, _ := r.Obj()["code"].(json.Number)
	v, _ := n.Int64()
	return int(v)
}

func (r response) Str(key string) string { s, _ := r.Obj()[key].(string); return s }

type M = map[string]any

type opts struct {
	headers map[string]string
	cookies []*http.Cookie
}

// send faz a requisição. path não leva o prefixo /api/v1. token é o cookie de sessão ("" = anônimo).
// body pode ser nil, string, []byte ou qualquer valor serializável em JSON.
func (e env) send(method, path, token string, body any, o opts) response {
	e.Helper()
	var reader io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		reader = strings.NewReader(b)
	case []byte:
		reader = bytes.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			e.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, "/api/v1"+path, reader)
	if reader == nil {
		req.Body = http.NoBody
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range o.headers {
		req.Header.Set(k, v)
	}
	if token != "" {
		req.AddCookie(&http.Cookie{Name: "token", Value: url.QueryEscape(token)})
	}
	for _, c := range o.cookies {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	res := response{Status: w.Code, Raw: w.Body.Bytes(), Cookies: w.Result().Cookies(), Header: w.Header()}
	d := json.NewDecoder(bytes.NewReader(res.Raw))
	d.UseNumber()
	_ = d.Decode(&res.JSON)
	return res
}

func (e env) do(method, path, token string, body any) response {
	e.Helper()
	return e.send(method, path, token, body, opts{})
}

// want faz a requisição e exige o status e, se code > 0, o código de erro.
func (e env) want(status, code int, method, path, token string, body any) response {
	e.Helper()
	res := e.do(method, path, token, body)
	e.check(res, status, code, method+" "+path)
	return res
}

func (e env) check(res response, status, code int, what string) {
	e.Helper()
	if res.Status != status || (code > 0 && res.Code() != code) {
		e.Errorf("%s: status %d (esperado %d), código %d (esperado %d): %s", what, res.Status, status, res.Code(), code, res.Raw)
	}
}

// ok exige que err seja nil.
func (e env) ok(err error) {
	e.Helper()
	if err != nil {
		e.Fatal(err)
	}
}

// count conta linhas de um modelo.
func (e env) count(model any, query string, args ...any) int64 {
	e.Helper()
	var n int64
	e.ok(e.db.Model(model).Where(query, args...).Count(&n).Error)
	return n
}

// field navega em objetos ("post.id") e listas ("0.name").
func field(v any, path string) any {
	for _, part := range strings.Split(path, ".") {
		switch t := v.(type) {
		case map[string]any:
			v = t[part]
		case []any:
			var i int
			if _, err := fmt.Sscan(part, &i); err != nil || i >= len(t) {
				return nil
			}
			v = t[i]
		default:
			return nil
		}
	}
	return v
}

func str(v any) string { return fmt.Sprint(v) }

func mustUint(e env, s string) uint64 {
	e.Helper()
	var n uint64
	if _, err := fmt.Sscan(s, &n); err != nil {
		e.Fatalf("id inválido %q", s)
	}
	return n
}

func mustCommunity(e env, name string) uint64 {
	e.Helper()
	var id uint64
	e.ok(e.db.Raw("SELECT id FROM communities WHERE lc_name = ?", name).Scan(&id).Error)
	return id
}
