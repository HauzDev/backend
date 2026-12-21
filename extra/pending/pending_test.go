package pending

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/extra"
	"hauz.dev/api/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m, "pending", 3) }

func newReq(t *testing.T) (*Request, string) {
	t.Helper()
	testenv.FlushRedis(t)
	payload, err := NewPayload(map[string]string{"senha": "segredo-muito-secreto"})
	if err != nil {
		t.Fatal(err)
	}
	r := &Request{UserID: 7, Methods: []Method{MethodOTP}, Action: "a", Payload: payload}
	id, err := Create(r)
	if err != nil || len(id) != 40 || r.ID != id {
		t.Fatalf("Create: %q %v", id, err)
	}
	return r, id
}

func TestCreateGetTake(t *testing.T) {
	_, id := newReq(t)
	got, err := Get(id, MethodOTP)
	if err != nil || got == nil || got.UserID != 7 || got.ID != id || got.Action != "a" {
		t.Fatalf("Get: %+v %v", got, err)
	}
	raw := extra.Redis().Get(context.Background(), keyPrefix+id).Val()
	if strings.Contains(raw, "segredo-muito-secreto") {
		t.Error("o pedido precisa estar cifrado no Redis")
	}
	if ttl := extra.Redis().TTL(context.Background(), keyPrefix+id).Val(); ttl <= 0 || ttl > DefaultTTL {
		t.Errorf("TTL %v", ttl)
	}
	if got, _ := Get(id, MethodCaptcha); got != nil {
		t.Error("método não permitido")
	}
	for _, bad := range []string{"", "naoexiste", strings.Repeat("a", 65)} {
		if got, err := Get(bad, MethodOTP); got != nil || err != nil {
			t.Errorf("Get(%q) = %+v %v", bad, got, err)
		}
	}
	taken, err := Take(id)
	if err != nil || taken == nil || taken.UserID != 7 {
		t.Fatalf("Take: %+v %v", taken, err)
	}
	if again, err := Take(id); again != nil || err != nil {
		t.Errorf("uso único: %+v %v", again, err)
	}
}

func TestTamperedRequestIsIgnored(t *testing.T) {
	_, id := newReq(t)
	ctx := context.Background()
	raw := extra.Redis().Get(ctx, keyPrefix+id).Val()
	// Copiar o pedido para outro req_id não funciona: o ID é autenticado.
	extra.Redis().Set(ctx, keyPrefix+"outro", raw, DefaultTTL)
	extra.Redis().Set(ctx, keyPrefix+"curto", "abc", DefaultTTL)
	for _, other := range []string{"outro", "curto"} {
		if got, err := Get(other, MethodOTP); got != nil || err != nil {
			t.Errorf("%s: %+v %v", other, got, err)
		}
		if got, err := Take(other); got != nil || err == nil {
			t.Errorf("Take(%s) deveria falhar", other)
		}
	}
}

func TestFailDiscardsAfterMaxAttempts(t *testing.T) {
	_, id := newReq(t)
	for range MaxAttempts - 1 {
		Fail(id)
	}
	if got, _ := Get(id, MethodOTP); got == nil {
		t.Fatal("ainda dentro das tentativas")
	}
	Fail(id)
	if got, _ := Get(id, MethodOTP); got != nil {
		t.Fatal("deveria ter sido descartado")
	}
}

func TestAllows(t *testing.T) {
	r := &Request{Methods: []Method{MethodOTP, MethodPasskey}}
	if !r.Allows(MethodPasskey) || r.Allows(MethodCaptcha) {
		t.Fatal("Allows")
	}
}

func TestRegisterDispatchRun(t *testing.T) {
	var got string
	var method Method
	Register("teste.acao", func(c *gin.Context, p json.RawMessage, v Verified) { got, method = string(p), v.Method })
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	if !Dispatch(c, "teste.acao", json.RawMessage(`1`), Verified{}) || got != "1" {
		t.Fatal("Dispatch")
	}
	r := &Request{Action: "teste.acao", Payload: json.RawMessage(`2`)}
	if !r.Run(c, Verified{Method: MethodOTP}) || got != "2" || method != MethodOTP {
		t.Fatal("Run")
	}
	if Dispatch(c, "nao.existe", nil, Verified{}) {
		t.Fatal("ação desconhecida")
	}
	defer func() {
		if recover() == nil {
			t.Error("registro duplicado deveria entrar em pânico")
		}
	}()
	Register("teste.acao", nil)
}

func TestNewPayloadError(t *testing.T) {
	if _, err := NewPayload(make(chan int)); err == nil {
		t.Fatal("tipo não serializável")
	}
}
