package main

import (
	"net"
	"net/http"
	"os"
	"testing"
	"time"

	"hauz.dev/api/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m, "server", 9) }

// Sobe o servidor de verdade, numa pasta com um .env vazio (o do projeto não é lido).
func TestServerStarts(t *testing.T) {
	testenv.DB(t)
	l, err := net.Listen("tcp", "0.0.0.0:8080")
	if err != nil {
		t.Skip("a porta 8080 está ocupada")
	}
	l.Close()
	t.Chdir(t.TempDir())
	if err := os.WriteFile(".env", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	go main()

	// Transporte próprio: o padrão está bloqueado pelo testenv.
	client := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{}}
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		res, err := client.Get("http://127.0.0.1:8080/api/v1/user/profile")
		if err == nil {
			res.Body.Close()
			if res.StatusCode != http.StatusUnauthorized {
				t.Errorf("status %d", res.StatusCode)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("o servidor não respondeu:", err)
		}
	}
}
