package routes_test

import (
	"strings"
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/pending"
	"hauz.dev/api/internal/testenv"
	"hauz.dev/api/routes/shared"
)

// A restrição de comunidade vale também para o destino de repost, citação e anúncio de evento.
func TestOrgRestrictionOnShareDestination(t *testing.T) {
	w := newOrgWorld(t)
	allowed := testenv.NewCommunity(t, w.db, w.out, "liberada", "")
	testenv.NewCommunity(t, w.db, w.out, "proibida", "")
	blocked := testenv.Channel(t, w.db, allowed.ID, "geral")
	channel := testenv.Channel(t, w.db, mustCommunity(w.env, "proibida"), "geral")
	w.db.Model(&w.org.Member).Update("permissions", uint64(db_enums.OrganizationRolePermPost))
	original := testenv.NewPost(t, w.db, w.out, "x")
	w.want(204, 0, "PUT", w.member(w.staff)+"/communities", w.boss.Token, M{"restricted": true, "communities": []string{"liberada"}})

	org := w.org.Organization.ID
	to := M{"organization_id": org, "community": "proibida", "channel_id": channel.ID}
	path := "/posts/" + str(original.ID)
	w.want(403, 13, "POST", path+"/repost", w.staff.Token, to)
	w.want(403, 13, "POST", path+"/quote", w.staff.Token, with(to, "data", []M{text("x")}))
	// O anúncio do evento vai para um canal da própria comunidade: vale a restrição de canal.
	w.want(204, 0, "PUT", w.member(w.staff)+"/access", w.boss.Token, M{"channels": M{"mode": "block", "ids": []uint64{blocked.ID}}})
	w.want(403, 13, "POST", "/communities/liberada/events", w.staff.Token, M{
		"organization_id": org, "channel_id": blocked.ID, "title": "t",
		"starts_at": time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
	})
	// Regras e barra lateral de canal bloqueado também.
	base, query := "/communities/liberada", "?organization_id="+str(org)+"&channel_id="+str(blocked.ID)
	at := M{"organization_id": org, "channel_id": blocked.ID}
	w.want(403, 13, "GET", base+"/rules"+query, w.staff.Token, nil)
	w.want(403, 13, "GET", base+"/sidebar"+query, w.staff.Token, nil)
	w.want(403, 13, "PUT", base+"/rules", w.staff.Token, with(at, "rules", []M{}))
	w.want(403, 13, "POST", base+"/rules/accept", w.staff.Token, at)
}

// Membro restrito não derruba o cargo que o restringe.
func TestOrgRestrictedCannotDropRestrictingRole(t *testing.T) {
	w := newOrgWorld(t)
	testenv.NewCommunity(t, w.db, w.out, "fechada", "")
	role := tables.OrganizationRole{OrganizationID: w.org.Organization.ID, Name: "Limite", Position: 100}
	w.ok(w.db.Omit("Organization").Create(&role).Error)
	base := "/organizations/" + str(w.org.Organization.ID)
	mine := base + "/members/" + w.manager.Profile.Username + "/roles/" + str(role.ID)
	w.want(204, 0, "PUT", base+"/roles/"+str(role.ID)+"/access", w.boss.Token, M{"communities": M{"mode": "block", "names": []string{"fechada"}}})
	w.want(204, 0, "POST", mine, w.boss.Token, nil)
	w.want(403, 13, "DELETE", mine, w.manager.Token, nil)
	w.want(204, 0, "DELETE", mine, w.boss.Token, nil)
}

// O limite de tentativas de OTP é por conta: um req_id novo não zera a contagem.
func TestOTPAttemptsPerAccount(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	secret := "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
	e.db.Model(&a.User).Updates(M{"otp_secret": secret, "otp_enabled": true})
	login := func() string {
		return e.want(403, 3, "POST", "/user/account/login", "", M{"email": a.User.Email, "password": testenv.Password}).Str("req_id")
	}
	const path = "/user/me/otp/verify"
	id := login()
	for i := range pending.MaxOTPAttempts {
		if i == 4 {
			id = login()
		}
		if i == 8 {
			id = login()
		}
		e.want(401, 1002, "POST", path, "", M{"req_id": id, "code": "abcdef"})
	}
	e.want(429, 4, "POST", path, "", M{"req_id": login(), "code": testenv.TOTP(secret, 0)})
}

// O endereço antigo é avisado quando o e-mail da conta muda.
func TestEmailChangeNotifiesOldAddress(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	sent := map[string]string{}
	original := shared.SendMail
	shared.SendMail = func(to string, m extra.Email) error { sent[to] += m.Text(); return nil }
	t.Cleanup(func() { shared.SendMail = original })
	e.want(200, 0, "PATCH", "/user/me/email", a.Token, M{"email": "novo@teste.dev", "password": testenv.Password})
	if !strings.Contains(sent[a.User.Email], "agora é novo@teste.dev") {
		t.Error("aviso ao e-mail antigo:", sent)
	}
}
