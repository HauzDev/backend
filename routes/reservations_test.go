package routes_test

import (
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestUsernameReservation(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	adm := e.staff("chefe", db_enums.UserRoleAdmin)

	// Perfil: o nome antigo só volta para quem o tinha.
	pa, pb := e.passkey(a), e.passkey(b)
	e.rename(a, pa, nil, "anita", 200, 0)
	e.rename(b, pb, nil, "Ana", 409, 1002)
	e.want(409, 0, "POST", "/organizations", b.Token, M{"username": "ana"})
	e.rename(a, pa, nil, "ana", 200, 0)

	// Organização.
	org := testenv.NewOrg(t, e.db, a, "empresa")
	orgID := org.Organization.ID
	e.rename(a, pa, &orgID, "firma", 200, 0)
	e.rename(b, pb, nil, "empresa", 409, 1002)
	e.rename(a, pa, nil, "empresa", 409, 1002) // nem a conta do dono

	// Pedido de organização, mesmo recusado.
	req := e.want(202, 0, "POST", "/organizations", a.Token, M{"username": "projeto"})
	e.want(204, 0, "PATCH", "/moderation/organization-requests/"+str(field(req.JSON, "request_id")), adm.Token, M{"status": "REJECTED"})
	e.want(409, 0, "POST", "/organizations", b.Token, M{"username": "projeto"})
	e.want(202, 0, "POST", "/organizations", a.Token, M{"username": "projeto"})

	// Depois do prazo, o nome fica livre.
	e.ok(e.db.Model(&tables.NameReservation{}).Where("lc_name = ?", "empresa").Update("expires_at", time.Now().Add(-time.Minute)).Error)
	e.rename(b, pb, nil, "empresa", 200, 0)
}
