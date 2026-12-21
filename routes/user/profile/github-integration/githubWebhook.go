package user_profile_github_integration

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

type githubRepo struct {
	FullName string `json:"full_name"`
	HTMLURL  string `json:"html_url"`
}

type githubEvent struct {
	Action     string     `json:"action"`
	Ref        string     `json:"ref"`
	Compare    string     `json:"compare"`
	Repository githubRepo `json:"repository"`
	Pusher     struct {
		Name string `json:"name"`
	} `json:"pusher"`
	Commits []struct {
		ID      string `json:"id"`
		Message string `json:"message"`
	} `json:"commits"`
	Release struct {
		TagName string `json:"tag_name"`
		Name    string `json:"name"`
		HTMLURL string `json:"html_url"`
	} `json:"release"`
	PullRequest struct {
		Number  int    `json:"number"`
		Title   string `json:"title"`
		HTMLURL string `json:"html_url"`
		Merged  bool   `json:"merged"`
		User    struct {
			Login string `json:"login"`
		} `json:"user"`
	} `json:"pull_request"`
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n-1]) + "…"
}

// githubPostText monta o título e o texto da postagem; ok=false para eventos ignorados.
func githubPostText(event string, e *githubEvent) (title string, text string, ok bool) {
	repo := e.Repository.FullName
	switch event {
	case "push":
		if len(e.Commits) == 0 {
			return "", "", false
		}
		branch := strings.TrimPrefix(e.Ref, "refs/heads/")
		var b strings.Builder
		fmt.Fprintf(&b, "%s enviou %d commit(s) para %s@%s\n", e.Pusher.Name, len(e.Commits), repo, branch)
		for i, cm := range e.Commits {
			if i == 10 {
				fmt.Fprintf(&b, "… e mais %d\n", len(e.Commits)-10)
				break
			}
			sha := cm.ID
			if len(sha) > 7 {
				sha = sha[:7]
			}
			fmt.Fprintf(&b, "- %s %s\n", sha, firstLine(cm.Message))
		}
		if e.Compare != "" {
			b.WriteString(e.Compare)
		}
		return "Push em " + repo, b.String(), true
	case "release":
		if e.Action != "published" {
			return "", "", false
		}
		name := e.Release.Name
		if name == "" {
			name = e.Release.TagName
		}
		return "Nova versão de " + repo, fmt.Sprintf("%s publicou %s (%s)\n%s", repo, name, e.Release.TagName, e.Release.HTMLURL), true
	case "pull_request":
		pr := e.PullRequest
		switch {
		case e.Action == "opened":
			return "Pull request em " + repo, fmt.Sprintf("%s abriu o PR #%d: %s\n%s", pr.User.Login, pr.Number, pr.Title, pr.HTMLURL), true
		case e.Action == "closed" && pr.Merged:
			return "Pull request em " + repo, fmt.Sprintf("PR #%d mesclado: %s\n%s", pr.Number, pr.Title, pr.HTMLURL), true
		}
	}
	return "", "", false
}

// POST /v1/user/profile/github-integration/:id
// Webhook do GitHub. Não usa cookie: é autenticado pela assinatura X-Hub-Signature-256.
// Eventos que viram postagem: push, release (published) e pull_request (opened, ou closed com merge).
func githubWebhook(c *gin.Context) {
	integrationID, ok := shared.ParamID(c, "id", githubNotFound)
	if !ok {
		return
	}
	payload, err := io.ReadAll(io.LimitReader(c.Request.Body, 5<<20))
	if err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	event := c.GetHeader("X-GitHub-Event")
	sig := strings.TrimPrefix(c.GetHeader("X-Hub-Signature-256"), "sha256=")

	var resp gin.H
	status := http.StatusNoContent
	claimed := "" // entrega reservada por esta requisição
	err = db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		gP, err := db_helpers.GetGithubIntegration(integrationID, tx)
		if err != nil {
			return err
		}
		g := *gP
		if g.ID == 0 {
			return shared.Err(http.StatusNotFound, githubNotFound)
		}
		got, err := hex.DecodeString(sig)
		secret, secretErr := extra.DecryptSecret(g.SecretToken)
		if secretErr != nil {
			return secretErr
		}
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(payload)
		if err != nil || !hmac.Equal(got, mac.Sum(nil)) {
			return shared.Err(http.StatusUnauthorized, githubInvalidSignature)
		}
		if event == "ping" {
			status, resp = http.StatusOK, gin.H{"pong": true}
			return nil
		}
		var e githubEvent
		if err := json.Unmarshal(payload, &e); err != nil {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		if !strings.EqualFold(e.Repository.FullName, g.Repository) {
			return shared.Err(http.StatusBadRequest, githubWrongRepository)
		}
		title, text, ok := githubPostText(event, &e)
		if !ok {
			return nil
		}

		profile, err := db_helpers.GetProfileByID(g.ProfileID, tx)
		if err != nil || profile == nil {
			return shared.Err(http.StatusNotFound, githubNotFound)
		}
		creator, err := db_helpers.GetUserByID(g.CreatorID, tx)
		if err != nil || creator == nil {
			return shared.Err(http.StatusNotFound, githubNotFound)
		}
		// O webhook não passa por sessão: a suspensão da conta precisa ser conferida aqui.
		banned, err := db_helpers.IsAccountBanned(creator.ID, tx)
		if err != nil {
			return err
		}
		if banned {
			return shared.Err(http.StatusForbidden, api_errors.AccountBanned)
		}

		key := githubDeliveryKey(g.ID, event, payload)
		first, err := claimGithubDelivery(key)
		if err != nil {
			return err
		}
		if !first {
			return nil // repetida: 204, sem nova postagem
		}
		claimed = key
		title = truncateRunes(title, 200)
		fragments := []_db.PostFragment{{Type: db_enums.PostFragmentText, Content: truncateRunes(strings.TrimSpace(text), 5000)}}
		post, err := db_helpers.CreatePost(fragments, profile, creator, nil, nil, &title, db_enums.PostTypeGithub, nil, tx)
		if err != nil {
			// Normalmente: quem criou a integração perdeu a permissão de postar pela organização.
			return shared.Err(http.StatusForbidden, api_errors.NoOrganizationPerm)
		}
		status, resp = http.StatusCreated, gin.H{"post_id": post.ID}
		return nil
	})
	if err != nil {
		if claimed != "" {
			releaseGithubDelivery(claimed)
		}
		shared.FailErr(c, err)
		return
	}
	if resp == nil {
		c.Status(status)
		return
	}
	c.JSON(status, resp)
}
