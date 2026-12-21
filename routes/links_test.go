package routes_test

import (
	"testing"

	"hauz.dev/api/internal/testenv"
)

func TestTrustedDomains(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	const path = "/user/me/trusted-domains"
	e.want(401, 1, "GET", path, "", nil)
	e.want(400, 5, "POST", path, a.Token, M{"domain": "https://x.com/"})
	e.want(204, 0, "POST", path, a.Token, M{"domain": "Example.COM."})
	e.want(204, 0, "POST", path, a.Token, M{"domain": "example.com"})
	if got := e.want(200, 0, "GET", path, a.Token, nil).Obj()["domains"].([]any); len(got) != 1 || got[0] != "example.com" {
		t.Error(got)
	}
	e.want(204, 0, "DELETE", path+"/example.com", a.Token, nil)
	if got := e.want(200, 0, "GET", path, a.Token, nil).Obj()["domains"].([]any); len(got) != 0 {
		t.Error(got)
	}
}

func TestLinkChannel(t *testing.T) {
	w := newWorld(t)
	const base = "/communities/com/channels"
	w.want(400, 5, "POST", base, w.owner.Token, M{"name": "site", "type": 3})
	w.want(400, 5, "POST", base, w.owner.Token, M{"name": "site", "type": 3, "url": "javascript:alert(1)"})
	w.want(400, 5, "POST", base, w.owner.Token, M{"name": "n", "type": 1, "url": "https://x.com"})
	link := w.want(201, 0, "POST", base, w.owner.Token, M{"name": "site", "type": 3, "url": "https://x.com/a"}).Obj()
	if link["url"] != "https://x.com/a" {
		t.Error(link)
	}
	one := base + "/" + str(link["id"])
	if got := w.want(200, 0, "PATCH", one, w.owner.Token, M{"url": "https://y.com"}).Str("url"); got != "https://y.com" {
		t.Error(got)
	}
	general := base + "/" + str(w.channel("geral").ID)
	w.want(400, 5, "PATCH", general, w.owner.Token, M{"url": "https://y.com"})
}
