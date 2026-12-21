package routes_test

import (
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/internal/testenv"
)

func TestReputation(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	voters := []*testenv.Account{a} // o voto gravado do autor não soma além do +1 inicial
	for range 3 {
		voters = append(voters, testenv.NewAccount(t, e.db, ""))
	}
	vote := func(p *tables.Post, kind db_enums.PostLikeType, who ...*testenv.Account) {
		for _, v := range who {
			e.ok(e.db.Omit("Post", "Profile").Create(&tables.PostLike{PostID: p.ID, ProfileID: v.Profile.ID, Type: kind}).Error)
		}
	}
	check := func(want string) {
		t.Helper()
		for _, path := range []string{"/profiles/ana", "/user/profile"} {
			got := e.want(200, 0, "GET", path, a.Token, nil)
			if str(field(got.JSON, "reputation")) != want {
				t.Error(path, "quer", want, string(got.Raw))
			}
		}
	}

	recalc := func() {
		t.Helper()
		_, err := db_helpers.RecalculateReputations(time.Now(), e.db)
		e.ok(err)
	}

	check("0")
	up := testenv.NewPost(t, e.db, a, "bom")
	vote(up, db_enums.PostLikeTypeLike, voters...) // saldo 3 (sem o do autor): log2(4) = 2
	down := testenv.NewPost(t, e.db, a, "ruim")
	vote(down, db_enums.PostLikeTypeDislike, voters[1]) // saldo -1: -1
	testenv.NewPost(t, e.db, a, "sem votos")            // saldo 0: 0
	check("0")                                          // só muda no cálculo diário
	recalc()
	check("1")

	vote(down, db_enums.PostLikeTypeDislike, voters[2], voters[3])
	check("1")
	recalc()
	check("0") // 2 - log2(4)
}

func TestReputationIgnoresInvitesAndOrganizations(t *testing.T) {
	e := setup(t)
	accounts := map[string]*testenv.Account{}
	for _, n := range []string{"ana", "pai", "avo", "bisavo", "filho", "neto", "bisneto", "irmao", "estranho"} {
		accounts[n] = testenv.NewAccount(t, e.db, n)
	}
	for _, l := range [][2]string{{"bisavo", "avo"}, {"avo", "pai"}, {"pai", "ana"}, {"pai", "irmao"}, {"ana", "filho"}, {"filho", "neto"}, {"neto", "bisneto"}} {
		testenv.NewInvite(t, e.db, &accounts[l[0]].User.ID, nil)
		// Cada conta de teste já tem um convite usado: só troca o dono.
		e.ok(e.db.Model(&tables.Invite{}).Where("used_by_id = ?", accounts[l[1]].User.ID).Update("owned_by_id", accounts[l[0]].User.ID).Error)
	}
	org := testenv.NewOrg(t, e.db, accounts["estranho"], "firma")

	post := testenv.NewPost(t, e.db, accounts["ana"], "oi")
	voters := []uint64{org.Profile.ID}
	for n, a := range accounts {
		if n != "ana" {
			voters = append(voters, a.Profile.ID)
		}
	}
	for _, id := range voters {
		e.ok(e.db.Omit("Post", "Profile").Create(&tables.PostLike{PostID: post.ID, ProfileID: id, Type: db_enums.PostLikeTypeLike}).Error)
	}

	// Ignorados: pai, filho e a org. Contam avo, bisavo, neto, bisneto, irmao e estranho: log2(1 + 6), arredondado.
	_, err := db_helpers.RecalculateReputations(time.Now(), e.db)
	e.ok(err)
	got := e.want(200, 0, "GET", "/profiles/ana", accounts["ana"].Token, nil)
	if str(field(got.JSON, "reputation")) != "3" {
		t.Error(string(got.Raw))
	}
}

func TestNextReputationRun(t *testing.T) {
	// 3h de Brasília = 6h UTC.
	at := func(day, hour int) time.Time { return time.Date(2026, 1, day, hour, 0, 0, 0, time.UTC) }
	for now, want := range map[time.Time]time.Time{at(1, 5): at(1, 6), at(1, 6): at(2, 6), at(31, 20): at(32, 6)} {
		if got := db_helpers.NextReputationRun(now); !got.Equal(want) {
			t.Error(now, got, "esperado", want)
		}
	}
}

func TestRecalculateReputationRoute(t *testing.T) {
	e := setup(t)
	admin := testenv.NewAccount(t, e.db, "chefe")
	mod := testenv.NewAccount(t, e.db, "mod")
	e.ok(e.db.Model(&admin.User).Update("role", uint64(db_enums.UserRoleAdmin)).Error)
	e.ok(e.db.Model(&mod.User).Update("role", uint64(db_enums.UserRoleModerator)).Error)
	// A mesma pessoa vota em três postagens: pesos 1, 1/√2 e 1/√3 (log2(2) + log2(1+1/√2) + log2(1+1/√3) ≈ 2,43 → 2).
	// Sem o peso decrescente, cada voto valeria 1 e a reputação seria 3.
	for _, text := range []string{"um", "dois", "tres"} {
		post := testenv.NewPost(t, e.db, mod, text)
		e.ok(e.db.Omit("Post", "Profile").Create(&tables.PostLike{PostID: post.ID, ProfileID: admin.Profile.ID, Type: db_enums.PostLikeTypeLike}).Error)
	}

	e.want(403, api_errors.NoPlatformPerm, "POST", "/moderation/reputation", mod.Token, nil)
	got := e.want(200, 0, "POST", "/moderation/reputation", admin.Token, nil)
	if str(field(got.JSON, "recalculated")) != "1" {
		t.Error(string(got.Raw))
	}
	got = e.want(200, 0, "GET", "/profiles/mod", admin.Token, nil)
	if str(field(got.JSON, "reputation")) != "2" {
		t.Error(string(got.Raw))
	}
}
