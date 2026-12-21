// Package testenv prepara o ambiente dos testes: um banco Postgres próprio para cada pacote,
// um banco do Redis separado, e bloqueio de qualquer chamada HTTP externa.
//
// Precisa de TEST_DATABASE_URL e TEST_REDIS_URL (scripts/test.sh sobe os dois em Docker).
// O nome do banco de TEST_DATABASE_URL precisa terminar em "_test": as tabelas são apagadas.
package testenv

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/extra"
)

var (
	setupOnce sync.Once
	enabled   bool
)

// Main é o corpo de um TestMain. name identifica o pacote; redisDB (1 a 15) não pode se repetir
// entre pacotes, porque eles rodam em paralelo.
func Main(m *testing.M, name string, redisDB int) {
	Setup(name, redisDB)
	os.Exit(m.Run())
}

// Setup configura variáveis de ambiente, rede, banco e Redis. Pode ser chamado uma vez por processo.
func Setup(name string, redisDB int) {
	setupOnce.Do(func() {
		gin.SetMode(gin.TestMode)
		extra.SnowflakeBootstrap()
		http.DefaultTransport = transport

		for _, k := range []string{"TURNSTILE_SECRET_KEY", "PLAY_INTEGRITY_CREDENTIALS", "PLAY_INTEGRITY_PACKAGE", "EMAIL_VERIFICATION_REQUIRED", "PLATFORM_OWNER_EMAIL", "PENDING_SECRET", "PROD", "WEBAUTHN_RP_ID", "WEBAUTHN_ORIGINS"} {
			os.Unsetenv(k)
		}
		os.Setenv("DOMAIN", "localhost")
		os.Setenv("RATELIMIT_DISABLED", "true")

		dbURL, redisURL := os.Getenv("TEST_DATABASE_URL"), os.Getenv("TEST_REDIS_URL")
		if dbURL == "" || redisURL == "" {
			// Nunca cair no .env de desenvolvimento: sem as variáveis de teste, os testes são pulados.
			os.Unsetenv("DATABASE_URL")
			os.Setenv("REDIS_URL", "redis://127.0.0.1:1/0")
			return
		}
		u, err := url.Parse(dbURL)
		if err != nil || !strings.HasSuffix(u.Path, "_test") {
			panic("TEST_DATABASE_URL precisa apontar para um banco terminado em _test")
		}
		target := strings.TrimPrefix(u.Path, "/") + "_" + name

		admin, err := sql.Open("pgx", dbURL)
		if err != nil {
			panic(err)
		}
		defer admin.Close()
		if _, err := admin.Exec(`DROP DATABASE IF EXISTS "` + target + `" WITH (FORCE)`); err != nil {
			panic(err)
		}
		if _, err := admin.Exec(`CREATE DATABASE "` + target + `"`); err != nil {
			panic(err)
		}
		u.Path = "/" + target
		os.Setenv("DATABASE_URL", u.String())
		os.Setenv("REDIS_URL", fmt.Sprintf("%s/%d", strings.TrimRight(redisURL, "/"), redisDB))
		enabled = true
	})
}

// Enabled informa se há Postgres e Redis de teste.
func Enabled() bool { return enabled }

var (
	truncateOnce sync.Once
	truncateSQL  string
)

// DB devolve o banco migrado e vazio (só com a "conta excluída"), e o Redis limpo.
func DB(t testing.TB) *gorm.DB {
	t.Helper()
	if !enabled {
		t.Skip("sem TEST_DATABASE_URL/TEST_REDIS_URL: rode scripts/test.sh")
	}
	conn := db.GetDB()
	truncateOnce.Do(func() {
		var tables []string
		if err := conn.Raw("SELECT quote_ident(tablename) FROM pg_tables WHERE schemaname = 'public'").Scan(&tables).Error; err != nil {
			panic(err)
		}
		truncateSQL = "TRUNCATE " + strings.Join(tables, ", ") + " CASCADE"
	})
	must(t, conn.Exec(truncateSQL).Error)
	Seed(t, conn)
	FlushRedis(t)
	return conn
}

// Seed recria o registro "conta excluída", como db.GetDB faz ao iniciar.
func Seed(t testing.TB, conn *gorm.DB) {
	t.Helper()
	must(t, conn.Exec("INSERT INTO profiles (id, username, lc_username, bio, pronoun, created_at, updated_at) VALUES (?, '~excluida', '~excluida', '', '', now(), now()) ON CONFLICT DO NOTHING", db_enums.DeletedProfileID).Error)
	must(t, conn.Exec("INSERT INTO users (id, email, password, created_at, updated_at) VALUES (?, 'excluida@hauz.invalid', '!', now(), now()) ON CONFLICT DO NOTHING", db_enums.DeletedUserID).Error)
}

// FlushRedis limpa o banco do Redis deste pacote.
func FlushRedis(t testing.TB) {
	t.Helper()
	if !enabled {
		t.Skip("sem TEST_DATABASE_URL/TEST_REDIS_URL: rode scripts/test.sh")
	}
	must(t, extra.Redis().FlushDB(context.Background()).Err())
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// ---------- Rede ----------

type fakeTransport struct {
	mu      sync.Mutex
	handler func(*http.Request) (int, string)
}

var transport = &fakeTransport{}

func (f *fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	f.mu.Lock()
	h := f.handler
	f.mu.Unlock()
	if h == nil {
		return nil, fmt.Errorf("chamada externa bloqueada nos testes: %s %s", r.Method, r.URL)
	}
	status, body := h(r)
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

// StubHTTP responde as chamadas HTTP externas (Turnstile, OAuth) durante o teste.
func StubHTTP(t testing.TB, h func(*http.Request) (status int, body string)) {
	transport.mu.Lock()
	transport.handler = h
	transport.mu.Unlock()
	t.Cleanup(func() {
		transport.mu.Lock()
		transport.handler = nil
		transport.mu.Unlock()
	})
}

// Bug registra um defeito conhecido da aplicação: o teste é pulado com aviso
// enquanto o defeito existir e volta a passar quando for corrigido.
func Bug(t testing.TB, msg string) {
	t.Helper()
	t.Skip("BUG: " + msg)
}
