package db_helpers_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/webauthn"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	h "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m, "helpers", 6) }

func ok(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func count(t testing.TB, conn *gorm.DB, model any, query string, args ...any) int64 {
	t.Helper()
	var n int64
	ok(t, conn.Model(model).Where(query, args...).Count(&n).Error)
	return n
}

func ginCtx(cookie string) *gin.Context {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Request.Header.Set("User-Agent", "navegador")
	if cookie != "" {
		c.Request.AddCookie(&http.Cookie{Name: "token", Value: url.QueryEscape(cookie)})
	}
	return c
}

func TestAccounts(t *testing.T) {
	conn := testenv.DB(t)
	invite := testenv.NewInvite(t, conn, nil, nil)

	if h.EmailUsed("nova@teste.dev", conn) {
		t.Fatal("e-mail livre")
	}
	id, err := h.CreateAcc("nova@teste.dev", "hash", invite.Code, conn)
	ok(t, err)
	if !h.EmailUsed("NOVA@teste.dev", conn) {
		t.Error("e-mail em uso, sem diferenciar maiúsculas")
	}
	user, err := h.AccByEmail("Nova@Teste.Dev", conn)
	ok(t, err)
	if user.ID != *id || user.Password != "hash" || user.Role != 1 || user.EmailVerified {
		t.Fatalf("%+v", user)
	}
	if _, err := h.AccByEmail("ninguem@teste.dev", conn); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("AccByEmail inexistente: %v", err)
	}
	got, err := h.GetUserByID(*id, nil) // nil usa a conexão global
	ok(t, err)
	if got.Email != "nova@teste.dev" {
		t.Error("GetUserByID")
	}
	if _, err := h.GetUserByID(999, conn); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("GetUserByID inexistente: %v", err)
	}

	for _, code := range []string{invite.Code, "naoexiste"} {
		if _, err := h.CreateAcc("outra@teste.dev", "x", code, conn); !errors.Is(err, h.ErrInviteUnavailable) {
			t.Errorf("convite %q: %v", code, err)
		}
	}
	if h.EmailUsed("outra@teste.dev", conn) {
		t.Error("a conta não podia ser criada sem convite")
	}
	free := testenv.NewInvite(t, conn, nil, nil)
	if _, err := h.CreateAcc("nova@teste.dev", "x", free.Code, conn); err == nil {
		t.Error("e-mail duplicado")
	}
	if !h.InviteValid(free.Code, conn) {
		t.Error("o convite precisa continuar livre depois da falha")
	}
}

func TestInvites(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")
	b := testenv.NewAccount(t, conn, "bia")
	conn.Delete(&tables.Invite{}, "used_by_id = ?", b.User.ID)
	invite := testenv.NewInvite(t, conn, &a.User.ID, nil)

	if !h.InviteValid(invite.Code, conn) || h.InviteValid("nada", conn) {
		t.Fatal("InviteValid")
	}
	if _, err := h.GetUserInvite(b.User.ID, conn); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("sem convite: %v", err)
	}
	ok(t, h.ConsumeInvite(invite.Code, b.User.ID, conn))
	if h.InviteValid(invite.Code, conn) {
		t.Error("convite usado continua válido")
	}
	if err := h.ConsumeInvite(invite.Code, a.User.ID, conn); !errors.Is(err, h.ErrInviteUnavailable) {
		t.Errorf("uso duplo: %v", err)
	}
	got, err := h.GetUserInvite(b.User.ID, conn)
	ok(t, err)
	if got.Code != invite.Code {
		t.Error("GetUserInvite")
	}
}

func TestSessions(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")

	token, err := h.GenerateSession(&a.User, conn, ginCtx(""))
	ok(t, err)
	parsed, err := extra.ParseSessionToken(*token)
	ok(t, err)
	session, err := h.GetUserSession(a.User.ID, parsed.Id, parsed.Token, conn)
	ok(t, err)
	if session.UserAgent != "navegador" || session.Token == parsed.Token || session.PasskeyID != nil || time.Until(session.ExpiresAt) < 700*24*time.Hour {
		t.Fatalf("%+v", session)
	}
	if nothing, err := h.GenerateSession(nil, conn, ginCtx("")); nothing != nil || err != nil {
		t.Errorf("usuário nulo: %v %v", nothing, err)
	}

	user, err := h.GetUserBySession(a.User.ID, parsed.Id, parsed.Token, conn)
	ok(t, err)
	if user.ID != a.User.ID {
		t.Fatal("GetUserBySession")
	}
	if _, err := h.GetUserSession(a.User.ID, parsed.Id, "errado", conn); err == nil {
		t.Error("token errado")
	}

	valid, _ := h.ValidateSessionToken(*parsed, []extra.SessionTokenType{extra.SessionTokenTypeUser}, conn)
	if !valid {
		t.Error("ValidateSessionToken")
	}
	bad := []extra.SessionToken{
		{Type: extra.SessionTokenTypeUser, Id: parsed.Id, Token: "errado", UserId: parsed.UserId},
		{Type: extra.SessionTokenTypeUser, Id: 0, Token: parsed.Token, UserId: parsed.UserId},
		{Type: extra.SessionTokenTypeUser, Id: parsed.Id, Token: parsed.Token},
		{Type: "Outro", Id: parsed.Id, Token: parsed.Token, UserId: parsed.UserId},
	}
	for i, tok := range bad {
		if v, s := h.ValidateSessionToken(tok, []extra.SessionTokenType{extra.SessionTokenTypeUser}, conn); v || s != nil {
			t.Errorf("token %d aceito", i)
		}
	}
	if v, _ := h.ValidateSessionToken(*parsed, nil, conn); v {
		t.Error("tipo não esperado")
	}
	if v, _ := h.ValidateSessionToken(extra.SessionToken{Type: "Outro"}, []extra.SessionTokenType{"Outro"}, conn); v {
		t.Error("tipo sem validação é inválido")
	}

	authed := func(cookie string) *tables.User {
		u, err := h.GetAuthedUserFromContext(ginCtx(cookie), conn)
		ok(t, err)
		return u
	}
	if u := authed(*token); u == nil || u.ID != a.User.ID {
		t.Fatal("GetAuthedUserFromContext")
	}
	if authed("") != nil || authed("lixo") != nil || authed(extra.GetSessionToken(a.User.ID, 1, "x")) != nil {
		t.Error("sem sessão válida não há usuário")
	}
	if _, err := h.GetAuthedUserFromContext(ginCtx("User !.!.!"), conn); err == nil {
		t.Error("cookie corrompido")
	}
	conn.Model(&tables.Session{}).Where("id = ?", parsed.Id).Update("expires_at", time.Now().Add(-time.Minute))
	if authed(*token) != nil {
		t.Error("sessão expirada")
	}
}

func punish(t *testing.T, conn *gorm.DB, a *testenv.Account, kind db_enums.PunishmentType, expires, revoked *time.Time) {
	t.Helper()
	ok(t, conn.Omit("User", "Punisher").Create(&tables.UserPunishment{UserID: a.User.ID, PunishedBy: db_enums.DeletedUserID, Type: kind, ExpiresAt: expires, RevokedAt: revoked}).Error)
}

func TestPunishments(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")
	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)

	banned := func() bool { return must(h.IsAccountBanned(a.User.ID, conn)) }
	punish(t, conn, a, db_enums.PunishmentWarn, nil, nil)
	punish(t, conn, a, db_enums.PunishmentSuspend, &past, nil)
	punish(t, conn, a, db_enums.PunishmentBan, nil, &past)
	if banned() {
		t.Fatal("aviso, suspensão vencida e ban revogado não bloqueiam")
	}
	if code := must(h.LoginBlock(a.User.ID, conn)); code != 0 {
		t.Fatal(code)
	}
	punish(t, conn, a, db_enums.PunishmentSuspend, &future, nil)
	if !banned() || must(h.LoginBlock(a.User.ID, conn)) != api_errors.AccountBanned {
		t.Fatal("suspensão em vigor")
	}
	// Sessão aberta deixa de valer.
	if u, err := h.GetAuthedUserFromContext(ginCtx(a.Token), conn); u != nil || err != nil {
		t.Errorf("conta suspensa autenticou: %v %v", u, err)
	}

	b := testenv.NewAccount(t, conn, "bia")
	conn.Delete(&tables.Invite{}, "used_by_id = ?", b.User.ID)
	if must(h.LoginBlock(b.User.ID, conn)) != api_errors.InviteRequired {
		t.Error("sem convite")
	}
}

func TestSecondFactorsAndPasskeys(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")
	factors := func() []string { return must(h.UserSecondFactors(&a.User, conn)) }
	if len(factors()) != 0 {
		t.Fatal(factors())
	}
	secret := "ABC"
	a.User.OTPSecret = &secret
	if len(factors()) != 0 {
		t.Error("segredo sem OTP ativado não conta")
	}
	a.User.OTPEnabled = true

	cred := &webauthn.Credential{ID: []byte("cred-1"), PublicKey: []byte("chave")}
	passkey, err := h.CreatePasskey(&a.User, "Notebook", cred, conn)
	ok(t, err)
	if passkey.ID == 0 || passkey.UserID != a.User.ID || passkey.Name != "Notebook" {
		t.Fatalf("%+v", passkey)
	}
	if _, err := h.CreatePasskey(&a.User, "De novo", cred, conn); err == nil {
		t.Error("credencial duplicada")
	}
	if got := factors(); len(got) != 2 || got[0] != "otp" || got[1] != "passkey" {
		t.Fatal(got)
	}
	if must(h.CountUserPasskeys(a.User.ID, conn)) != 1 {
		t.Error("CountUserPasskeys")
	}

	wu, err := h.LoadWebAuthnUser(&a.User, conn)
	ok(t, err)
	if len(wu.Passkeys) != 1 || len(wu.WebAuthnCredentials()) != 1 || wu.WebAuthnName() != a.User.Email || wu.WebAuthnDisplayName() != a.User.Email {
		t.Fatalf("%+v", wu)
	}
	if string(wu.WebAuthnID()) != string(h.WebAuthnHandle(a.User.ID)) || len(wu.WebAuthnID()) != 8 {
		t.Error("handle")
	}
	if p := wu.PasskeyByCredentialID([]byte("cred-1")); p == nil || p.ID != passkey.ID {
		t.Error("PasskeyByCredentialID")
	}
	if wu.PasskeyByCredentialID([]byte("nao")) != nil {
		t.Error("credencial inexistente")
	}
	if _, err := h.LoadWebAuthnUser(nil, conn); err == nil {
		t.Error("usuário nulo")
	}

	cred.Authenticator.SignCount = 9
	ok(t, h.SavePasskeyUse(passkey, cred, conn))
	wu = must(h.LoadWebAuthnUser(&a.User, conn))
	if wu.WebAuthnCredentials()[0].Authenticator.SignCount != 9 || wu.Passkeys[0].LastUsedAt == nil {
		t.Error("SavePasskeyUse")
	}

	token, err := h.GenerateSessionWithPasskey(&a.User, &passkey.ID, conn, ginCtx(""))
	ok(t, err)
	parsed := must(extra.ParseSessionToken(*token))
	if s := must(h.GetUserSession(a.User.ID, parsed.Id, parsed.Token, conn)); s.PasskeyID == nil || *s.PasskeyID != passkey.ID {
		t.Error("sessão ligada à passkey")
	}

	wa, err := h.WebAuthn()
	ok(t, err)
	if wa.Config.RPID != "localhost" || wa.Config.RPOrigins[0] != "https://localhost" {
		t.Errorf("%+v", wa.Config)
	}
}

func TestSettings(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")
	s := must(h.GetUserSettings(a.User.ID, conn))
	if !s.AllowOrganizationInvites || !s.SearchEngineIndexing || !s.NotifyFollows || !s.NotifyFollowRequests || !s.NotifyAcknowledgments || !s.NotifyEventStarted {
		t.Fatalf("padrões: %+v", s)
	}
	conn.Model(&tables.UserSettings{}).Where("user_id = ?", a.User.ID).Update("notify_follows", false)
	if must(h.GetUserSettings(a.User.ID, conn)).NotifyFollows {
		t.Error("a configuração salva foi sobrescrita")
	}
}

func TestDeleteAccount(t *testing.T) {
	conn := testenv.DB(t)
	del := func(id uint64) error {
		return conn.Transaction(func(tx *gorm.DB) error { return h.DeleteAccount(id, tx) })
	}
	for _, id := range []uint64{999, db_enums.DeletedUserID} {
		if err := del(id); !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Errorf("apagar %d: %v", id, err)
		}
	}

	banned := testenv.NewAccount(t, conn, "banida")
	punish(t, conn, banned, db_enums.PunishmentBan, nil, nil)
	if err := del(banned.User.ID); !errors.Is(err, h.ErrAccountBanned) {
		t.Error(err)
	}
	owner := testenv.NewAccount(t, conn, "donacom")
	testenv.NewCommunity(t, conn, owner, "minha", "")
	if err := del(owner.User.ID); !errors.Is(err, h.ErrOwnsCommunities) {
		t.Error(err)
	}
	boss := testenv.NewAccount(t, conn, "chefe")
	org := testenv.NewOrg(t, conn, boss, "empresa")
	if err := del(boss.User.ID); !errors.Is(err, h.ErrOwnsOrganizations) {
		t.Error(err)
	}
	// Com um segundo dono, pode sair.
	partner := testenv.NewAccount(t, conn, "socia")
	org.Add(t, conn, partner, "accepted", org.Owner)
	ok(t, del(boss.User.ID))

	// Árvore de convites: a -> b -> c.
	a := testenv.NewAccount(t, conn, "ana")
	b := testenv.NewAccount(t, conn, "bia")
	c := testenv.NewAccount(t, conn, "caio")
	conn.Delete(&tables.Invite{}, "used_by_id IN ?", []uint64{b.User.ID, c.User.ID})
	testenv.NewInvite(t, conn, &a.User.ID, &b.User.ID)
	testenv.NewInvite(t, conn, &b.User.ID, &c.User.ID)
	var mine tables.Invite
	conn.First(&mine, "used_by_id = ?", a.User.ID)

	answered := testenv.NewPost(t, conn, a, "com resposta")
	reply := testenv.NewPost(t, conn, c, "resposta", testenv.ReplyTo(answered))
	alone := testenv.NewPost(t, conn, a, "sozinha")
	report := tables.Report{ReporterID: a.User.ID, TargetType: db_enums.ReportTargetProfile, ProfileID: c.Profile.ID, Reason: db_enums.ReportReasonSpam}
	ok(t, conn.Create(&report).Error)

	ok(t, del(a.User.ID))

	if count(t, conn, &tables.User{}, "id = ?", a.User.ID) != 0 || count(t, conn, &tables.Profile{}, "id = ?", a.Profile.ID) != 0 {
		t.Fatal("conta e perfil deveriam sumir")
	}
	if count(t, conn, &tables.Session{}, "user_id IN ?", []uint64{a.User.ID, b.User.ID, c.User.ID}) != 0 {
		t.Error("toda a árvore de convidados é deslogada")
	}
	if count(t, conn, &tables.Invite{}, "owned_by_id = ?", a.User.ID) != 0 {
		t.Error("convites da conta revogados")
	}
	if !h.InviteValid(mine.Code, conn) {
		t.Error("o convite que a conta usou volta a ficar livre")
	}
	var kept tables.Post
	ok(t, conn.Preload("Fragments").First(&kept, "id = ?", answered.ID).Error)
	if kept.ProfileID != db_enums.DeletedProfileID || !kept.Deleted || len(kept.Fragments) != 0 {
		t.Errorf("postagem com resposta vira marcador: %+v", kept)
	}
	if count(t, conn, &tables.Post{}, "id = ?", alone.ID) != 0 || count(t, conn, &tables.Post{}, "id = ? AND parent_id = ?", reply.ID, answered.ID) != 1 {
		t.Error("postagens")
	}
	if count(t, conn, &tables.Report{}, "reporter_id = ?", db_enums.DeletedUserID) != 1 {
		t.Error("denúncia passa para a conta excluída")
	}

	// Conta sem perfil.
	invite := testenv.NewInvite(t, conn, nil, nil)
	id := must(h.CreateAcc("semperfil@teste.dev", "x", invite.Code, conn))
	ok(t, del(*id))
}
