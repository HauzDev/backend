package routes_test

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

const (
	oauthVerifier = "verifier-de-teste-com-mais-de-quarenta-e-tres-caracteres"
	oauthCallback = "https://app.exemplo.dev/callback"
)

func oauthChallenge() string {
	sum := sha256.Sum256([]byte(oauthVerifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// oauthForm chama uma rota form-encoded do provedor.
func (e env) oauthForm(path string, values url.Values) response {
	e.Helper()
	return e.send("POST", path, "", values.Encode(), opts{headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}})
}

func (e env) bearer(path, token string) response {
	e.Helper()
	return e.send("GET", path, "", nil, opts{headers: map[string]string{"Authorization": "Bearer " + token}})
}

// newApp cria um app confidencial e devolve client_id e client_secret.
func (e env) newApp(token, username string) (string, string) {
	e.Helper()
	res := e.want(201, 0, "POST", "/oauth2/apps", token, M{"username": username, "name": "App", "confidential": true, "redirect_uris": []string{oauthCallback}})
	return str(field(res.JSON, "app.client_id")), res.Str("client_secret")
}

func authorizeBody(clientID, scope string) M {
	return M{"response_type": "code", "client_id": clientID, "redirect_uri": oauthCallback, "scope": scope,
		"state": "xyz", "code_challenge": oauthChallenge(), "code_challenge_method": "S256", "approve": true}
}

func (e env) authorizeCode(token, clientID, scope string) string {
	e.Helper()
	res := e.want(200, 0, "POST", "/oauth2/authorize", token, authorizeBody(clientID, scope))
	u, err := url.Parse(res.Str("redirect_to"))
	e.ok(err)
	code := u.Query().Get("code")
	if code == "" || u.Query().Get("state") != "xyz" || u.Query().Get("iss") != "https://localhost" {
		e.Fatalf("redirect_to inesperado: %s", res.Raw)
	}
	return code
}

func codeForm(clientID, secret, code string) url.Values {
	return url.Values{"grant_type": {"authorization_code"}, "client_id": {clientID}, "client_secret": {secret},
		"code": {code}, "redirect_uri": {oauthCallback}, "code_verifier": {oauthVerifier}}
}

func refreshForm(clientID, secret, refresh string) url.Values {
	return url.Values{"grant_type": {"refresh_token"}, "client_id": {clientID}, "client_secret": {secret}, "refresh_token": {refresh}}
}

func (e env) oauthError(res response, status int, code string) {
	e.Helper()
	if res.Status != status || res.Str("error") != code {
		e.Errorf("esperava %d %s, veio %d: %s", status, code, res.Status, res.Raw)
	}
}

func TestOAuth2Apps(t *testing.T) {
	e := setup(t)
	dev := testenv.NewAccount(t, e.db, "dev")
	other := testenv.NewAccount(t, e.db, "other")
	id, secret := e.newApp(dev.Token, "MeuApp")
	body := M{"username": "meuapp", "name": "x", "confidential": false, "redirect_uris": []string{oauthCallback}}
	e.want(409, 1002, "POST", "/oauth2/apps", other.Token, body)
	for _, bad := range []string{"http://exemplo.dev/cb", "javascript:alert(1)", "https://a.dev/cb#x", "data:text/html,x"} {
		e.want(400, 1004, "POST", "/oauth2/apps", dev.Token, M{"username": "outroapp", "name": "x", "confidential": false, "redirect_uris": []string{bad}})
	}
	e.want(400, 1001, "POST", "/oauth2/apps", dev.Token, M{"username": "hauzapp", "name": "x", "confidential": false, "redirect_uris": []string{oauthCallback}})

	e.want(200, 0, "GET", "/oauth2/apps", dev.Token, nil)
	if res := e.want(200, 0, "GET", "/oauth2/apps/"+id, dev.Token, nil); strings.Contains(string(res.Raw), "secret") || res.Str("id") != "" {
		t.Errorf("campos a mais: %s", res.Raw)
	}
	e.want(404, 1006, "GET", "/oauth2/apps/"+id, other.Token, nil)
	e.want(400, 1003, "PATCH", "/oauth2/apps/"+id, dev.Token, M{"username": "novo"})
	e.want(200, 0, "PATCH", "/oauth2/apps/"+id, dev.Token, M{"name": "Novo nome"})
	rotated := e.want(200, 0, "POST", "/oauth2/apps/"+id+"/secret", dev.Token, nil).Str("client_secret")
	code := e.authorizeCode(other.Token, id, "identify")
	e.oauthError(e.oauthForm("/oauth2/token", codeForm(id, secret, code)), 401, "invalid_client")
	access := e.oauthForm("/oauth2/token", codeForm(id, rotated, code)).Str("access_token")

	e.want(204, 0, "DELETE", "/oauth2/apps/"+id, dev.Token, nil)
	e.oauthError(e.bearer("/oauth2/userinfo", access), 401, "invalid_token")
	e.want(409, 1002, "POST", "/oauth2/apps", other.Token, body) // username ocupado para sempre
}

func TestOAuth2Flow(t *testing.T) {
	e := setup(t)
	dev := testenv.NewAccount(t, e.db, "dev")
	user := testenv.NewAccount(t, e.db, "ana")
	id, secret := e.newApp(dev.Token, "cliente")

	q := url.Values{}
	for k, v := range authorizeBody(id, "profile email") {
		if s, ok := v.(string); ok {
			q.Set(k, s)
		}
	}
	e.want(200, 0, "GET", "/oauth2/authorize?"+q.Encode(), user.Token, nil)
	e.want(401, 1, "GET", "/oauth2/authorize?"+q.Encode(), "", nil)

	bad := authorizeBody(id, "profile")
	bad["redirect_uri"] = "https://mal.dev/cb"
	e.want(400, 1002, "POST", "/oauth2/authorize", user.Token, bad)
	for key, value := range map[string]string{"scope": "messages", "code_challenge_method": "plain"} {
		b := authorizeBody(id, "profile")
		b[key] = value
		if res := e.want(200, 0, "POST", "/oauth2/authorize", user.Token, b); !strings.Contains(res.Str("redirect_to"), "error=invalid_") {
			t.Errorf("%s: %s", key, res.Raw)
		}
	}
	denied := authorizeBody(id, "profile")
	denied["approve"] = false
	if res := e.want(200, 0, "POST", "/oauth2/authorize", user.Token, denied); !strings.Contains(res.Str("redirect_to"), "error=access_denied") {
		t.Errorf("recusa: %s", res.Raw)
	}
	// Formulário de outro site não autoriza nada.
	e.check(e.send("POST", "/oauth2/authorize", user.Token, authorizeBody(id, "email"), opts{headers: map[string]string{"Content-Type": "text/plain"}}), 400, 5, "text/plain")

	code := e.authorizeCode(user.Token, id, "profile email")
	wrong := codeForm(id, secret, code)
	wrong.Set("code_verifier", strings.Repeat("a", 43))
	e.oauthError(e.oauthForm("/oauth2/token", wrong), 400, "invalid_grant")
	tokens := e.oauthForm("/oauth2/token", codeForm(id, secret, code))
	e.check(tokens, 200, 0, "token")
	access, refresh := tokens.Str("access_token"), tokens.Str("refresh_token")

	info := e.bearer("/oauth2/userinfo", access)
	if info.Str("sub") != str(user.User.ID) || info.Str("preferred_username") != "ana" || info.Str("email") != "ana@teste.dev" {
		t.Errorf("userinfo: %s", info.Raw)
	}
	// O access token não é uma sessão, e sem o escopo não há comunidades.
	e.want(401, 1, "GET", "/user/sessions", access, nil)
	e.oauthError(e.bearer("/oauth2/communities", access), 403, "insufficient_scope")

	// Rotação e reuso.
	next := e.oauthForm("/oauth2/token", refreshForm(id, secret, refresh))
	e.check(next, 200, 0, "refresh")
	e.oauthError(e.oauthForm("/oauth2/token", refreshForm(id, secret, refresh)), 400, "invalid_grant")
	e.oauthError(e.bearer("/oauth2/userinfo", next.Str("access_token")), 401, "invalid_token")

	// Código reutilizado derruba os tokens dele.
	code = e.authorizeCode(user.Token, id, "identify")
	first := e.oauthForm("/oauth2/token", codeForm(id, secret, code))
	only := e.bearer("/oauth2/userinfo", first.Str("access_token"))
	if only.Str("sub") == "" || only.Str("email") != "" {
		t.Errorf("identify: %s", only.Raw)
	}
	e.oauthError(e.oauthForm("/oauth2/token", codeForm(id, secret, code)), 400, "invalid_grant")
	e.oauthError(e.bearer("/oauth2/userinfo", first.Str("access_token")), 401, "invalid_token")

	// Revogação pelo app (Basic) e pela conta.
	tokens = e.oauthForm("/oauth2/token", codeForm(id, secret, e.authorizeCode(user.Token, id, "identify")))
	basic := "Basic " + base64.StdEncoding.EncodeToString([]byte(id+":"+secret))
	e.check(e.send("POST", "/oauth2/revoke", "", "token="+tokens.Str("refresh_token"),
		opts{headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded", "Authorization": basic}}), 200, 0, "revoke")
	e.oauthError(e.bearer("/oauth2/userinfo", tokens.Str("access_token")), 401, "invalid_token")

	tokens = e.oauthForm("/oauth2/token", codeForm(id, secret, e.authorizeCode(user.Token, id, "identify")))
	pending := e.authorizeCode(user.Token, id, "identify")
	if res := e.want(200, 0, "GET", "/user/me/apps", user.Token, nil); len(res.List()) != 1 {
		t.Errorf("apps autorizados: %s", res.Raw)
	}
	e.want(204, 0, "DELETE", "/user/me/apps/"+id, user.Token, nil)
	e.oauthError(e.bearer("/oauth2/userinfo", tokens.Str("access_token")), 401, "invalid_token")
	e.oauthError(e.oauthForm("/oauth2/token", refreshForm(id, secret, tokens.Str("refresh_token"))), 400, "invalid_grant")
	e.oauthError(e.oauthForm("/oauth2/token", codeForm(id, secret, pending)), 400, "invalid_grant")

	// Conta banida: o token para de valer.
	tokens = e.oauthForm("/oauth2/token", codeForm(id, secret, e.authorizeCode(user.Token, id, "identify")))
	e.ok(e.db.Omit("User").Create(&tables.UserPunishment{UserID: user.User.ID, Type: db_enums.PunishmentBan, PunishedBy: dev.User.ID}).Error)
	e.oauthError(e.bearer("/oauth2/userinfo", tokens.Str("access_token")), 401, "invalid_token")

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/.well-known/oauth-authorization-server", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"S256"`) {
		t.Errorf("metadados: %d %s", w.Code, w.Body)
	}
}

func TestOAuth2Communities(t *testing.T) {
	e := setup(t)
	dev := testenv.NewAccount(t, e.db, "dev")
	owner := testenv.NewAccount(t, e.db, "dona")
	user := testenv.NewAccount(t, e.db, "ana")
	open := testenv.NewCommunity(t, e.db, owner, "aberta", "")
	authed := testenv.NewCommunity(t, e.db, owner, "logados", db_enums.CommunityVisibilityTypeAuthed)
	private := testenv.NewCommunity(t, e.db, owner, "secreta", db_enums.CommunityVisibilityTypePrivate)
	testenv.NewCommunity(t, e.db, owner, "alheia", "")
	for _, c := range []*tables.Community{open, authed, private} {
		testenv.Join(t, e.db, c.ID, user)
	}
	general := testenv.Channel(t, e.db, open.ID, "geral")
	authedGeneral := testenv.Channel(t, e.db, authed.ID, "geral")
	privateGeneral := testenv.Channel(t, e.db, private.ID, "geral")
	hidden := testenv.Channel(t, e.db, open.ID, "off-topic")
	guest := testenv.Role(t, e.db, open.ID, db_enums.CommunityRoleGuest)
	e.ok(e.db.Exec("UPDATE community_channel_role_perms SET allowed_perms = 0, denied_perms = ? WHERE community_channel_id = ? AND community_role_id = ?",
		db_enums.CommunityPermViewChannels, hidden.ID, guest.ID).Error)
	testenv.NewPost(t, e.db, owner, "oi", testenv.InChannel(general))
	testenv.NewPost(t, e.db, owner, "oi logados", testenv.InChannel(authedGeneral))
	testenv.NewPost(t, e.db, owner, "segredo", testenv.InChannel(privateGeneral))

	id, secret := e.newApp(dev.Token, "leitor")
	access := e.oauthForm("/oauth2/token", codeForm(id, secret, e.authorizeCode(user.Token, id, "communities"))).Str("access_token")

	res := e.bearer("/oauth2/communities", access)
	e.check(res, 200, 0, "communities")
	body := string(res.Raw)
	if len(res.List()) != 2 || field(res.JSON, "0.name") != "aberta" || field(res.JSON, "1.name") != "logados" ||
		strings.Contains(str(field(res.JSON, "0.channels")), "off-topic") {
		t.Errorf("comunidades: %s", body)
	}
	path := func(name string, channel uint64) string {
		return "/oauth2/communities/" + name + "/channels/" + str(channel) + "/posts"
	}
	for name, ch := range map[string]uint64{"aberta": general.ID, "logados": authedGeneral.ID} {
		if res := e.bearer(path(name, ch), access); res.Status != 200 || len(res.List()) != 1 {
			t.Errorf("%s: %d %s", name, res.Status, res.Raw)
		}
	}
	e.check(e.bearer(path("secreta", privateGeneral.ID), access), 404, 9, "privada")
	e.check(e.bearer(path("aberta", hidden.ID), access), 404, 9, "canal oculto")
	e.check(e.bearer(path("aberta", privateGeneral.ID), access), 404, 9, "canal de outra comunidade")
}

func TestOAuth2CORS(t *testing.T) {
	setup(t)
	call := func(method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Origin", "https://app.exemplo.dev")
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
		return w
	}
	for _, path := range []string{"/.well-known/oauth-authorization-server", "/api/v1/oauth2/token", "/api/v1/oauth2/revoke",
		"/api/v1/oauth2/userinfo", "/api/v1/oauth2/communities", "/api/v1/oauth2/communities/go/channels/1/posts"} {
		w := call(http.MethodOptions, path)
		if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != "*" || w.Header().Get("Access-Control-Allow-Credentials") != "" ||
			!strings.Contains(w.Header().Get("Access-Control-Allow-Headers"), "Authorization") {
			t.Errorf("preflight %s: %d %v", path, w.Code, w.Header())
		}
	}
	// A resposta de erro também precisa ser legível pelo app.
	if w := call(http.MethodGet, "/api/v1/oauth2/userinfo"); w.Code != 401 || w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("userinfo: %d %v", w.Code, w.Header())
	}
	// Rotas com cookie não são liberadas.
	for _, path := range []string{"/api/v1/oauth2/authorize", "/api/v1/oauth2/apps", "/api/v1/user/me/apps", "/api/v1/user/sessions"} {
		for _, method := range []string{http.MethodOptions, http.MethodGet} {
			if got := call(method, path).Header().Get("Access-Control-Allow-Origin"); got != "" {
				t.Errorf("%s %s liberado: %q", method, path, got)
			}
		}
	}
}
