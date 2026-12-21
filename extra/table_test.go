package extra_test

import (
	"strings"
	"testing"

	"hauz.dev/api/extra"
)

func TestUsernameTable(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"abc", true}, {"ABC", true}, {"a_c", true}, {"___", true}, {"123", true}, {"a1b2c3", true},
		{strings.Repeat("z", 30), true}, {strings.Repeat("z", 31), false}, {"ab", false}, {"", false},
		{"a b", false}, {"a-b", false}, {"a.b", false}, {"a@b", false}, {"ação", false}, {"a\nb", false},
		{"abc\n", false}, {" abc", false}, {"abc ", false}, {"a/b", false}, {"😀😀😀", false}, {"~abc", false},
	}
	for _, c := range cases {
		if got := extra.ValidateUsername(c.in); got != c.want {
			t.Errorf("ValidateUsername(%q) = %v, quer %v", c.in, got, c.want)
		}
	}
}

func TestCommunityNameTable(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"ab", true}, {"AB", true}, {"a1", true}, {"11", true}, {strings.Repeat("c", 30), true},
		{strings.Repeat("c", 31), false}, {"a", false}, {"", false}, {"a_b", false}, {"a-b", false},
		{"a b", false}, {"ação", false}, {"ab\n", false}, {" ab", false}, {"a.b", false},
	}
	for _, c := range cases {
		if got := extra.ValidateCommunityName(c.in); got != c.want {
			t.Errorf("ValidateCommunityName(%q) = %v, quer %v", c.in, got, c.want)
		}
	}
}

func TestUsernameBlockedTable(t *testing.T) {
	for _, n := range []string{"hauz", "HAUZ", "hauzdev", "hauz_x", "xhauz", "my_hauz", "admin", "adm", "Admin", "api", "home", "com", "profile", "perfil", "rio", "arroz", "gui", "guidf", "maria", "  admin  "} {
		if !extra.IsUsernameBlocked(n) {
			t.Errorf("%q deveria estar bloqueado", n)
		}
	}
	for _, n := range []string{"", "carlos", "administrador", "apis", "homer", "xhauzx", "profiles", "guilherme", "adm1n"} {
		if extra.IsUsernameBlocked(n) {
			t.Errorf("%q não deveria estar bloqueado", n)
		}
	}
}

func TestCommunityBlockedTable(t *testing.T) {
	for _, n := range []string{"search", "SEARCH", " search ", "hauz", "xhauzx", "myhauz", "hauzcommunity", "admin", "api", "gui"} {
		if !extra.IsCommunityNameBlocked(n) {
			t.Errorf("%q deveria estar bloqueada", n)
		}
	}
	for _, n := range []string{"", "golang", "searching", "gaming", "musica"} {
		if extra.IsCommunityNameBlocked(n) {
			t.Errorf("%q não deveria estar bloqueada", n)
		}
	}
}

func TestConvStringTable(t *testing.T) {
	ok := map[string]uint64{"0": 0, "1": 1, "007": 7, "18446744073709551615": ^uint64(0), "9007199254740993": 9007199254740993}
	for in, want := range ok {
		if got, err := extra.ConvStringToUint64(in); err != nil || got != want {
			t.Errorf("ConvStringToUint64(%q) = %d, %v", in, got, err)
		}
	}
	for _, in := range []string{"", " 1", "1 ", "+1", "-0", "0x1F", "1e3", "1_000", "12abc", "1.0", "18446744073709551616", "١٢"} {
		if _, err := extra.ConvStringToUint64(in); err == nil {
			t.Errorf("ConvStringToUint64(%q) deveria falhar", in)
		}
	}
}

func TestConvUint64Table(t *testing.T) {
	for n, want := range map[uint64]string{0: "0", 9: "9", 10: "10", 1 << 32: "4294967296", ^uint64(0): "18446744073709551615"} {
		if got := extra.ConvUint64ToString(n); got != want {
			t.Errorf("ConvUint64ToString(%d) = %q", n, got)
		}
	}
}

func TestSha256Vectors(t *testing.T) {
	for in, want := range map[string]string{
		"":    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		"abc": "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
	} {
		if got := extra.Sha256(in); got != want {
			t.Errorf("Sha256(%q) = %s", in, got)
		}
	}
	if extra.Sha256("a") == extra.Sha256("b") || len(extra.Sha256("x")) != 64 {
		t.Error("hashes devem diferir e ter 64 hex")
	}
}

func TestGenStringLengths(t *testing.T) {
	for _, n := range []int{1, 2, 8, 16, 32, 64, 100} {
		s, err := extra.GenString(n)
		if err != nil || len(s) != n {
			t.Errorf("GenString(%d) = %q (%d), %v", n, s, len(s), err)
		}
	}
	a, _ := extra.GenString(32)
	b, _ := extra.GenString(32)
	if a == b {
		t.Error("strings aleatórias iguais")
	}
}

func TestPasswordEntropyTable(t *testing.T) {
	for _, p := range []string{"", "123456", "password", "aaaaaaaaaaaa", "qwertyuiop", "gui@example.com"} {
		if extra.PasswordGetEntropy(p, "gui@example.com") {
			t.Errorf("senha fraca %q aceita", p)
		}
	}
	if !extra.PasswordGetEntropy("correct-horse-battery-staple-9Zq!", "x@y.com") {
		t.Error("senha forte recusada")
	}
}

func TestSnowflakeMonotonic(t *testing.T) {
	var last uint64
	for range 2000 {
		id := extra.NextSnowflake()
		if id <= last {
			t.Fatalf("%d <= %d", id, last)
		}
		last = id
	}
}

func TestPasswordHashesAreSalted(t *testing.T) {
	a, err1 := extra.PasswordHash("mesma senha")
	b, err2 := extra.PasswordHash("mesma senha")
	if err1 != nil || err2 != nil || a == b {
		t.Fatalf("hashes deveriam diferir: %v %v", err1, err2)
	}
	for _, h := range []string{a, b} {
		if ok, err := extra.PasswordVerify("mesma senha", h); !ok || err != nil {
			t.Error("verificação falhou")
		}
		if ok, _ := extra.PasswordVerify("outra senha", h); ok {
			t.Error("senha errada aceita")
		}
	}
}
