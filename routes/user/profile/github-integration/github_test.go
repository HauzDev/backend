package user_profile_github_integration

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTextHelpers(t *testing.T) {
	if firstLine("a\nb") != "a" || firstLine("a") != "a" {
		t.Error("firstLine")
	}
	if truncateRunes("ação", 4) != "ação" || truncateRunes("ações", 4) != "açõ…" {
		t.Error("truncateRunes conta runas")
	}
}

func TestGithubPostText(t *testing.T) {
	commits := strings.Repeat(`{"id":"abc","message":"m"},`, 12)
	cases := []struct {
		event, payload, want string // want vazio = evento ignorado
	}{
		{"push", `{"ref":"refs/heads/dev","commits":[` + strings.TrimSuffix(commits, ",") + `],"compare":"URL"}`, "… e mais 2\nURL"},
		{"push", `{"commits":[]}`, ""},
		{"release", `{"action":"published","release":{"tag_name":"v1","html_url":"U"}}`, "publicou v1 (v1)\nU"},
		{"release", `{"action":"published","release":{"tag_name":"v1","name":"Um"}}`, "publicou Um (v1)"},
		{"release", `{"action":"created"}`, ""},
		{"pull_request", `{"action":"opened","pull_request":{"number":3,"title":"T","user":{"login":"l"}}}`, "l abriu o PR #3: T"},
		{"pull_request", `{"action":"closed","pull_request":{"number":3,"title":"T","merged":true}}`, "PR #3 mesclado: T"},
		{"pull_request", `{"action":"closed","pull_request":{"merged":false}}`, ""},
		{"issues", `{}`, ""},
	}
	for _, c := range cases {
		var e githubEvent
		if err := json.Unmarshal([]byte(c.payload), &e); err != nil {
			t.Fatal(err)
		}
		e.Repository.FullName = "a/b"
		title, text, ok := githubPostText(c.event, &e)
		if ok != (c.want != "") || !strings.Contains(text, c.want) || (ok && !strings.Contains(title, "a/b")) {
			t.Errorf("%s %s: %q %q %v", c.event, c.payload, title, text, ok)
		}
	}
}
