package routes_test

import (
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/internal/testenv"
)

func TestOTPLifecycle(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	e.want(401, 1, "POST", "/user/me/otp/renew", "", M{"password": testenv.Password})
	e.want(401, 1, "DELETE", "/user/me/otp", "", nil)
	e.want(400, 1001, "DELETE", "/user/me/otp", a.Token, nil)

	e.want(400, 5, "POST", "/user/me/otp/renew", a.Token, nil)
	e.want(401, 1003, "POST", "/user/me/otp/renew", a.Token, M{"password": "errada"})
	res := e.want(200, 0, "POST", "/user/me/otp/renew", a.Token, M{"password": testenv.Password})
	id, secret := res.Str("req_id"), res.Str("secret")
	if secret == "" || res.Str("otpauth_url") == "" {
		t.Fatal(res.Obj())
	}
	const verify = "/user/me/otp/verify"
	if _, ok := res.Obj()["recovery_codes"]; ok {
		t.Fatal("códigos de recuperação antes da confirmação")
	}
	body := M{"req_id": id, "code": testenv.TOTP(secret, 0)}
	e.want(400, 1001, "POST", verify, "", body) // exige a sessão
	e.want(400, 1001, "POST", verify, b.Token, body)
	e.want(401, 1002, "POST", verify, a.Token, M{"req_id": id, "code": "abc"})
	got := e.want(200, 0, "POST", verify, a.Token, body)
	if got.Str("message_code") != "OTP_ENABLED" {
		t.Error(got.Obj())
	}
	if n := len(got.Obj()["recovery_codes"].([]any)); n != 12 {
		t.Fatal("códigos de recuperação:", n)
	}

	// Renovar com OTP ligado exige o código atual antes de gerar outro segredo.
	step := func() { e.db.Model(&a.User).Update("otp_last_step", 0) }
	step()
	res = e.want(403, 3, "POST", "/user/me/otp/renew", a.Token, M{"password": testenv.Password})
	renewed := e.want(200, 0, "POST", verify, a.Token, M{"req_id": res.Str("req_id"), "code": testenv.TOTP(secret, 0)})
	if renewed.Str("secret") == "" || renewed.Str("secret") == secret {
		t.Error(renewed.Obj())
	}

	step()
	res = e.want(403, 3, "DELETE", "/user/me/otp", a.Token, nil)
	got = e.want(200, 0, "POST", verify, a.Token, M{"req_id": res.Str("req_id"), "code": testenv.TOTP(secret, 0)})
	if got.Str("message_code") != "OTP_DISABLED" || e.count(&tables.User{}, "id = ? AND otp_enabled = false AND otp_secret IS NULL", a.User.ID) != 1 {
		t.Error(got.Obj())
	}
}

func TestChangeEmail(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	testenv.NewAccount(t, e.db, "bia")
	const path = "/user/me/email"
	body := func(email, pass string) M { return M{"email": email, "password": pass} }
	e.want(400, 5, "PATCH", path, a.Token, body("x", testenv.Password))
	e.want(401, 1, "PATCH", path, "", body("n@teste.dev", testenv.Password))
	e.want(401, 1001, "PATCH", path, a.Token, body("n@teste.dev", "errada"))
	e.want(409, 1002, "PATCH", path, a.Token, body("BIA@teste.dev", testenv.Password))
	e.want(200, 0, "PATCH", path, a.Token, body("ana@teste.dev", testenv.Password))
	if e.count(&tables.User{}, "id = ? AND email_verified", a.User.ID) != 1 {
		t.Error("o mesmo e-mail continua verificado")
	}
	e.want(200, 0, "PATCH", path, a.Token, body("Novo@Teste.dev", testenv.Password))
	if e.count(&tables.User{}, "id = ? AND email = 'novo@teste.dev' AND NOT email_verified", a.User.ID) != 1 {
		t.Error("e-mail novo precisa ser verificado de novo")
	}
}

func TestChangePassword(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	_, other := testenv.NewSession(t, e.db, a.User.ID, nil)
	const path = "/user/me/password"
	const next = "Zk3!pLm8@qRt5#vBn1&hJd"
	body := func(cur, nw string) M { return M{"current_password": cur, "new_password": nw} }
	e.want(400, 5, "PATCH", path, a.Token, M{})
	e.want(401, 1, "PATCH", path, "", body(testenv.Password, next))
	e.want(401, 1001, "PATCH", path, a.Token, body("errada", next))
	e.want(400, 1002, "PATCH", path, a.Token, body(testenv.Password, "123456"))
	e.want(200, 0, "PATCH", path, a.Token, body(testenv.Password, next))
	e.want(200, 0, "GET", "/user/profile", a.Token, nil)
	e.want(401, 1, "GET", "/user/profile", other, nil) // outras sessões caem
	var user tables.User
	e.ok(e.db.First(&user, "id = ?", a.User.ID).Error)
	if ok, _ := extra.PasswordVerify(next, user.Password); !ok {
		t.Error("senha não mudou")
	}
}

func TestPrivacyAndNotificationSettings(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	for _, path := range []string{"/user/me/language", "/user/me/privacy", "/user/me/notifications"} {
		e.want(400, 5, "PATCH", path, a.Token, "[")
		e.want(401, 1, "PATCH", path, "", M{})
		e.want(200, 0, "PATCH", path, a.Token, nil)
	}
	e.want(400, 5, "PATCH", "/user/me/language", a.Token, M{"language": "xx"})
	e.want(200, 0, "PATCH", "/user/me/language", a.Token, M{"language": "en"})
	if saved := e.want(200, 0, "PATCH", "/user/me/language", a.Token, M{}).Obj()["language"]; saved != "en" {
		t.Error(saved)
	}
	res := e.want(200, 0, "PATCH", "/user/me/privacy", a.Token, M{"allow_organization_invites": false, "search_engine_indexing": false})
	if res.Obj()["allow_organization_invites"] != false || res.Obj()["search_engine_indexing"] != false {
		t.Error(res.Obj())
	}
	res = e.want(200, 0, "PATCH", "/user/me/notifications", a.Token, M{"follows": false, "events": false})
	if res.Obj()["follows"] != false || res.Obj()["events"] != false || res.Obj()["acknowledgments"] != true || res.Obj()["follow_requests"] != true {
		t.Error(res.Obj())
	}
}

func TestNotifications(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	var ids []uint64
	for i := range 3 {
		n := tables.Notification{ProfileID: a.Profile.ID, ActorID: &b.Profile.ID, Type: db_enums.NotificationComment, CreatedAt: time.Now().Add(time.Duration(i) * time.Second)}
		e.ok(e.db.Omit("Profile", "Actor").Create(&n).Error)
		ids = append(ids, n.ID)
	}
	const path = "/user/me/notifications"
	e.want(401, 1, "GET", path, "", nil)
	e.want(401, 1, "POST", path+"/read", "", nil)
	e.want(400, 5, "GET", path+"?organization_id=x", a.Token, nil)
	list := e.want(200, 0, "GET", path+"?limit=2", a.Token, nil)
	if str(list.Obj()["unread"]) != "3" || len(field(list.JSON, "notifications").([]any)) != 2 || str(field(list.JSON, "notifications.0.actor.username")) != "bia" {
		t.Fatal(string(list.Raw))
	}
	// Outra conta não marca as minhas.
	e.want(204, 0, "POST", path+"/read", b.Token, M{"ids": []uint64{ids[0]}})
	e.want(204, 0, "POST", path+"/read", a.Token, M{"ids": []uint64{ids[0]}})
	list = e.want(200, 0, "GET", path+"?unread=true", a.Token, nil)
	if str(list.Obj()["unread"]) != "2" || len(field(list.JSON, "notifications").([]any)) != 2 {
		t.Error(string(list.Raw))
	}
	e.want(204, 0, "POST", path+"/read", a.Token, nil)
	if str(e.want(200, 0, "GET", path, a.Token, nil).Obj()["unread"]) != "0" {
		t.Error("tudo lido")
	}
}

func TestDeleteAccount(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	owner := testenv.NewAccount(t, e.db, "dona")
	testenv.NewCommunity(t, e.db, owner, "com", "")
	boss := testenv.NewAccount(t, e.db, "chefe")
	testenv.NewOrg(t, e.db, boss, "empresa")
	body := M{"password": testenv.Password}
	e.want(400, 5, "DELETE", "/user/me", a.Token, M{})
	e.want(401, 1, "DELETE", "/user/me", "", body)
	e.want(401, 1001, "DELETE", "/user/me", a.Token, M{"password": "errada"})
	e.want(409, 1002, "DELETE", "/user/me", owner.Token, body)
	e.want(409, 1003, "DELETE", "/user/me", boss.Token, body)
	res := e.want(200, 0, "DELETE", "/user/me", a.Token, body)
	if res.Str("message_code") != "ACCOUNT_DELETED" || e.count(&tables.User{}, "id = ?", a.User.ID) != 0 {
		t.Error(res.Obj())
	}
	e.want(401, 1, "GET", "/user/profile", a.Token, nil)
}

func TestActivityNotifications(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	c := testenv.NewAccount(t, e.db, "caio")
	p := testenv.NewPost(t, e.db, a, "oi")
	post := "/posts/" + str(p.ID)
	count := func(who *testenv.Account, kind db_enums.NotificationType) int64 {
		return e.count(&tables.Notification{}, "profile_id = ? AND type = ?", who.Profile.ID, kind)
	}

	e.want(201, 0, "POST", "/posts", b.Token, M{"parent_id": p.ID, "data": []M{{"type": "TEXT", "content": "olha @Caio, @ana e x@caio.dev."}}})
	e.want(201, 0, "POST", post+"/repost", b.Token, M{})
	e.want(201, 0, "POST", post+"/like", b.Token, M{"type": "UPVOTE"})
	// @ana já recebe o aviso de comentário.
	for kind, want := range map[db_enums.NotificationType][2]int64{
		db_enums.NotificationComment: {1, 0}, db_enums.NotificationRepost: {1, 0},
		db_enums.NotificationLike: {1, 0}, db_enums.NotificationMention: {0, 1},
	} {
		if got := [2]int64{count(a, kind), count(c, kind)}; got != want {
			t.Error(kind, got, want)
		}
	}

	res := e.want(200, 0, "PATCH", "/user/me/notifications", a.Token, M{"likes": false, "events": false})
	if res.Obj()["likes"] != false || res.Obj()["event_started"] != false || res.Obj()["comments"] != true {
		t.Error(res.Obj())
	}
	e.want(201, 0, "POST", post+"/like", c.Token, M{"type": "UPVOTE"})
	if count(a, db_enums.NotificationLike) != 1 {
		t.Error("toggle desligado não notifica")
	}
}
