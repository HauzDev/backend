package routes_test

import (
	"testing"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

// passkey cadastra uma passkey na conta e devolve o autenticador.
func (e env) passkey(a *testenv.Account) *authenticator {
	e.T.Helper()
	auth := newAuthenticator(e.T)
	begin := e.want(200, 0, "POST", "/user/me/passkeys", a.Token, M{"password": testenv.Password})
	e.want(201, 0, "POST", "/user/me/passkeys", a.Token, M{"req_id": begin.Str("req_id"), "credential": auth.register(begin.Obj()["options"])})
	return auth
}

// rename troca o username (senha, depois passkey) e confere o status e o código da conclusão.
func (e env) rename(a *testenv.Account, auth *authenticator, org *uint64, username string, status, code int) response {
	e.T.Helper()
	body := M{"username": username, "password": testenv.Password}
	if org != nil {
		body["organization_id"] = *org
	}
	step := e.want(403, 3, "PATCH", "/user/profile/username", a.Token, body)
	return e.want(status, code, "POST", "/user/me/passkey/verify", a.Token, M{"req_id": step.Str("req_id"), "credential": auth.assert(step.Obj()["passkey_options"])})
}

func TestUsernameRoute(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	org := testenv.NewOrg(t, e.db, a, "empresa")
	orgID := org.Organization.ID
	const path = "/user/profile/username"

	e.want(401, 1, "PATCH", path, "", M{"username": "novoxx", "password": testenv.Password})
	e.want(400, 5, "PATCH", path, a.Token, M{"username": "a!", "password": testenv.Password})
	e.want(400, 5, "PATCH", path, a.Token, M{"username": "novo"})
	e.want(401, 1001, "PATCH", path, a.Token, M{"username": "novo", "password": "errada"})
	// Sem passkey na conta, não troca.
	e.want(403, 1003, "PATCH", path, a.Token, M{"username": "novo", "password": testenv.Password})
	// O username não muda por PATCH /user/profile.
	e.want(400, 5, "PATCH", "/user/profile", a.Token, M{"username": "novo"})

	auth := e.passkey(a)
	// Organização: precisa ser membro com permissão.
	e.want(403, 12, "PATCH", path, b.Token, M{"username": "novo", "password": testenv.Password, "organization_id": orgID})

	e.rename(a, auth, nil, "ana2", 200, 0)
	e.rename(a, auth, nil, "bia", 409, 1002)
	e.rename(a, auth, &orgID, "firma", 200, 0)
	if e.count(&tables.OrganizationAuditLog{}, "organization_id = ? AND action_flag = ?", orgID, db_enums.OrganizationAuditUsernameChanged) != 1 {
		t.Error("auditoria do username da organização")
	}
	// Perfil da organização: PATCH /user/profile com organization_id, e fica na auditoria.
	e.want(200, 0, "PATCH", "/user/profile", a.Token, M{"organization_id": orgID, "bio": "nova"})
	if e.count(&tables.OrganizationAuditLog{}, "organization_id = ? AND action_flag = ?", orgID, db_enums.OrganizationAuditProfileUpdated) != 1 {
		t.Error("auditoria do perfil da organização")
	}

	// Limite: 4 por semana em cada perfil (a organização já usou 1, a conta 1).
	e.rename(a, auth, nil, "ana3", 200, 0)
	e.rename(a, auth, nil, "ana4", 200, 0)
	e.rename(a, auth, nil, "ana5", 200, 0)
	e.rename(a, auth, nil, "ana6", 429, 1004)
	e.rename(a, auth, &orgID, "firma2", 200, 0)
}
