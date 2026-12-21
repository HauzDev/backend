package routes_test

import (
	"testing"

	"hauz.dev/api/internal/testenv"
)

func TestUsernameAvailability(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	testenv.NewAccount(t, e.db, "bianca")
	check := func(name string, available bool, reason any) {
		t.Helper()
		res := e.want(200, 0, "GET", "/user/profile/username/"+name, a.Token, nil).Obj()
		if res["available"] != available || res["reason"] != reason {
			t.Error(name, res)
		}
	}
	e.want(401, 1, "GET", "/user/profile/username/livre", "", nil)
	check("livre", true, nil)
	check("ANA", true, nil) // o próprio
	check("Bianca", false, "taken")
	check("a!", false, "invalid")
	check("abcdefghijklmnopqrstuv", false, "invalid")
	check("hauzfan", false, "blocked")
}
