package routes_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/internal/testenv"
)

// Ciclo de vida de um app: criação, visibilidade, whitelist, troca de token, imagens, instalação em
// comunidade, verificação pela moderação e exclusão. Cobre as rotas de apps que não tinham teste.
func TestAppsLifecycle(t *testing.T) {
	useMemoryStore(t)
	e := setup(t)
	dona := testenv.NewAccount(t, e.db, "dona")
	testenv.NewAccount(t, e.db, "alvo") // quem entra na whitelist
	org := testenv.NewOrg(t, e.db, dona, "empresa")
	orgURL := "/organizations/" + str(org.Organization.ID)
	admin := e.staff("chefe", db_enums.UserRoleAdmin)
	testenv.NewCommunity(t, e.db, dona, "comunidade", db_enums.CommunityVisibilityTypePublic)

	created := e.want(201, 0, "POST", orgURL+"/apps", dona.Token, M{"username": "robo", "name": "Robô", "bio": "oi"})
	appID := str(field(created.JSON, "app.id"))
	appToken := created.Str("token")
	if appToken == "" {
		t.Fatal("criação sem token")
	}
	appURL := "/apps/" + appID

	// Privado: quem não gerencia o app não o enxerga.
	e.want(404, api_errors.InvalidApp, "GET", appURL, "", nil)
	e.want(204, 0, "PATCH", appURL, dona.Token, M{"public": true, "name": "Robô 2"})
	e.want(200, 0, "GET", appURL, "", nil)
	e.want(200, 0, "GET", "/apps/by-username/robo", "", nil)
	if got := e.want(200, 0, "GET", orgURL+"/apps", dona.Token, nil); len(got.List()) != 1 {
		t.Fatalf("listagem da organização: %d apps", len(got.List()))
	}

	// Whitelist: quem está nela aparece na lista até ser removido.
	e.want(204, 0, "PUT", appURL+"/whitelist/alvo", dona.Token, nil)
	if got := e.want(200, 0, "GET", appURL+"/whitelist", dona.Token, nil); len(got.List()) != 1 {
		t.Fatalf("whitelist: %d perfis", len(got.List()))
	}
	e.want(204, 0, "DELETE", appURL+"/whitelist/alvo", dona.Token, nil)
	if got := e.want(200, 0, "GET", appURL+"/whitelist", dona.Token, nil); len(got.List()) != 0 {
		t.Fatalf("whitelist depois de remover: %d perfis", len(got.List()))
	}

	// Trocar o token entrega outro e invalida o anterior.
	reset := e.want(200, 0, "POST", appURL+"/token", dona.Token, nil)
	if newToken := reset.Str("token"); newToken == "" || newToken == appToken {
		t.Fatal("reset de token não entregou um token novo")
	}

	// Imagens de perfil do app.
	e.want(200, 0, "PUT", appURL+"/avatar", dona.Token, pngBytes(t, 256, 256))
	e.want(200, 0, "PUT", appURL+"/banner", dona.Token, pngBytes(t, 900, 300))

	// Instalação em comunidade pública.
	e.want(204, 0, "POST", "/communities/comunidade/apps/"+appID, dona.Token, M{})
	if got := e.want(200, 0, "GET", "/communities/comunidade/apps", dona.Token, nil); len(got.List()) != 1 {
		t.Fatalf("apps da comunidade: %d", len(got.List()))
	}
	e.want(204, 0, "DELETE", "/communities/comunidade/apps/"+appID, dona.Token, M{})

	// Verificação é de moderação (Admin); quem não é staff não pode.
	e.want(403, api_errors.NoPlatformPerm, "PUT", "/moderation/apps/"+appID+"/verification", dona.Token, M{"reason": "teste"})
	e.want(204, 0, "PUT", "/moderation/apps/"+appID+"/verification", admin.Token, M{"reason": "teste"})
	e.want(204, 0, "DELETE", "/moderation/apps/"+appID+"/verification", admin.Token, M{"reason": "teste"})

	// Só o dono da organização apaga o app.
	e.want(204, 0, "DELETE", appURL, dona.Token, nil)
	e.want(404, api_errors.InvalidApp, "GET", appURL, "", nil)
}

// O gateway aceita o token do app no cabeçalho Authorization e responde "ready"; sem token, recusa.
func TestAppGateway(t *testing.T) {
	e := setup(t)
	dona := testenv.NewAccount(t, e.db, "dona")
	org := testenv.NewOrg(t, e.db, dona, "empresa")
	created := e.want(201, 0, "POST", "/organizations/"+str(org.Organization.ID)+"/apps", dona.Token, M{"username": "robo", "name": "Robô"})
	appToken := created.Str("token")

	server := httptest.NewServer(engine)
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	// O DefaultTransport dos testes bloqueia rede; este cliente só fala com o servidor local.
	client := &http.Client{Transport: &http.Transport{}}
	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/api/v1/apps/gateway"

	if _, res, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPClient: client}); err == nil || res.StatusCode != 401 {
		t.Fatal("gateway sem token não deveria conectar")
	}
	header := http.Header{}
	header.Set("Authorization", appToken)
	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: header, HTTPClient: client})
	if err != nil {
		t.Fatal("gateway com token:", err)
	}
	defer conn.CloseNow()
	var msg map[string]any
	if err := wsjson.Read(ctx, conn, &msg); err != nil || msg["type"] != "ready" {
		t.Fatalf("primeira mensagem do gateway: %v (%v)", msg, err)
	}
}
