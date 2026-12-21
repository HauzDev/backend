package routes_test

import (
	"fmt"
	"testing"

	"hauz.dev/api/internal/testenv"
)

func TestAffiliation(t *testing.T) {
	e := setup(t)
	owner := testenv.NewAccount(t, e.db, "dona")
	ana := testenv.NewAccount(t, e.db, "ana")
	fora := testenv.NewAccount(t, e.db, "fora")
	um := testenv.NewOrg(t, e.db, owner, "orgum")
	dois := testenv.NewOrg(t, e.db, owner, "orgdois")
	um.Add(t, e.db, ana, "accepted") // sem cargo nenhum
	dois.Add(t, e.db, ana, "pending")
	const path = "/user/profile/affiliation"
	of := func(json any) any { return field(json, "affiliated_by") }

	e.want(401, 0, "GET", path, "", nil)
	if got := e.want(200, 0, "GET", path+"/options", ana.Token, nil); len(got.List()) != 1 {
		t.Error("só organizações com convite aceito são opção", got.JSON)
	}
	e.want(404, 1002, "PATCH", path, ana.Token, M{"username": "orgum"})
	e.want(404, 1002, "DELETE", path, ana.Token, nil)
	e.want(400, 5, "POST", path, ana.Token, M{})
	e.want(404, 8, "POST", path, ana.Token, M{"username": "fora"})
	e.want(403, 8, "POST", path, fora.Token, M{"username": "orgum"})
	e.want(403, 8, "POST", path, ana.Token, M{"username": "orgdois"})

	if got := e.want(200, 0, "POST", path, ana.Token, M{"username": "orgum"}); of(got.JSON) != "orgum" {
		t.Error("filiação", got.JSON)
	}
	e.want(409, 1001, "POST", path, ana.Token, M{"username": "orgum"})
	e.want(409, 1001, "PATCH", path, ana.Token, M{"username": "ORGUM"})

	// Aparece onde o perfil aparece.
	if got := e.want(200, 0, "GET", "/profiles/ana", "", nil); of(got.JSON) != "orgum" {
		t.Error("perfil público", got.JSON)
	}
	if got := e.want(200, 0, "GET", path, ana.Token, nil); of(got.JSON) != "orgum" {
		t.Error("minha filiação", got.JSON)
	}
	testenv.Follow(t, e.db, ana, fora)
	if got := e.want(200, 0, "GET", "/profiles/fora/followers", ana.Token, nil); field(got.JSON, "0.affiliated_by") != "orgum" {
		t.Error("lista de seguidores", got.JSON)
	}
	post := testenv.NewPost(t, e.db, ana, "oi")
	if got := e.want(200, 0, "GET", "/posts/"+str(post.ID), ana.Token, nil); field(got.JSON, "author.affiliated_by") != "orgum" {
		t.Error("postagem", got.JSON)
	}
	if got := e.want(200, 0, "GET", "/profiles/orgum/affiliates", "", nil); len(got.List()) != 1 || field(got.JSON, "0.username") != "ana" {
		t.Error("filiados", got.JSON)
	}

	// Contagem de filiados: ausente quando não há nenhum, organização ou não.
	if got := e.want(200, 0, "GET", "/profiles/orgum", "", nil); str(field(got.JSON, "affiliates_count")) != "1" {
		t.Error("contagem de filiados", got.JSON)
	}
	for _, p := range []string{"ana", "orgdois"} {
		if got := e.want(200, 0, "GET", "/profiles/"+p, "", nil); field(got.JSON, "affiliates_count") != nil {
			t.Error("contagem deveria ser omitida", got.JSON)
		}
	}

	// Trocar e desfiliar.
	e.want(200, 0, "POST", path, owner.Token, M{"username": "orgum"})
	if got := e.want(200, 0, "PATCH", path, owner.Token, M{"username": "orgdois"}); of(got.JSON) != "orgdois" {
		t.Error("troca", got.JSON)
	}
	e.want(204, 0, "DELETE", path, owner.Token, nil)

	// Sair da organização desfaz a filiação, mesmo que volte depois.
	e.want(204, 0, "DELETE", "/organizations/"+str(um.Organization.ID)+"/members/id/"+str(ana.User.ID), ana.Token, nil)
	um.Add(t, e.db, ana, "accepted")
	if got := e.want(200, 0, "GET", "/profiles/ana", "", nil); of(got.JSON) != nil {
		t.Error("filiação sobrou", got.JSON)
	}
}

func TestOrganizationMemberOfOrganization(t *testing.T) {
	e := setup(t)
	owner := testenv.NewAccount(t, e.db, "dona")
	ana := testenv.NewAccount(t, e.db, "ana")
	mae := testenv.NewOrg(t, e.db, owner, "orgmae")
	filha := testenv.NewOrg(t, e.db, owner, "orgfilha")
	mae.Add(t, e.db, ana, "accepted")
	maeURL := "/organizations/" + str(mae.Organization.ID)
	filhaURL := "/organizations/" + str(filha.Organization.ID)
	as := M{"username": "orgmae", "organization_id": filha.Organization.ID}
	const path = "/user/profile/affiliation"

	e.want(403, 13, "POST", maeURL+"/organizations/orgfilha", ana.Token, nil)
	e.want(400, 5, "POST", maeURL+"/organizations/orgmae", owner.Token, nil)
	e.want(403, 8, "POST", path, owner.Token, as)
	e.want(201, 0, "POST", maeURL+"/organizations/orgfilha", owner.Token, nil)
	e.want(409, 1001, "POST", maeURL+"/organizations/orgfilha", owner.Token, nil)
	e.want(403, 8, "POST", path, owner.Token, as) // convite ainda pendente
	if got := e.want(200, 0, "GET", filhaURL+"/memberships", owner.Token, nil); field(got.JSON, "0.status") != "pending" {
		t.Error("convites", got.JSON)
	}
	e.want(204, 0, "POST", filhaURL+"/memberships/orgmae", owner.Token, nil)
	e.want(404, 1002, "POST", filhaURL+"/memberships/orgmae", owner.Token, nil)
	if got := e.want(200, 0, "GET", maeURL+"/organizations", owner.Token, nil); field(got.JSON, "0.username") != "orgfilha" {
		t.Error("membros", got.JSON)
	}

	if got := e.want(200, 0, "GET", fmt.Sprintf("%s/options?organization_id=%d", path, filha.Organization.ID), owner.Token, nil); len(got.List()) != 1 {
		t.Error("opções da organização", got.JSON)
	}
	e.want(403, 13, "POST", path, ana.Token, as)
	e.want(200, 0, "POST", path, owner.Token, as)
	if got := e.want(200, 0, "GET", "/profiles/orgfilha", "", nil); field(got.JSON, "affiliated_by") != "orgmae" {
		t.Error("filiação da organização", got.JSON)
	}

	// Remover o vínculo desfaz a filiação.
	e.want(204, 0, "DELETE", maeURL+"/organizations/orgfilha", owner.Token, nil)
	if got := e.want(200, 0, "GET", "/profiles/orgfilha", "", nil); field(got.JSON, "affiliated_by") != nil {
		t.Error("filiação sobrou", got.JSON)
	}
	e.want(201, 0, "POST", maeURL+"/organizations/orgfilha", owner.Token, nil)
	e.want(204, 0, "DELETE", filhaURL+"/memberships/orgmae", owner.Token, nil)
}
