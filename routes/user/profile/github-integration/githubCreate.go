package user_profile_github_integration

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

var repoRegex = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}$`)

type githubCreateBody struct {
	extra.OptionalOrg
	Repository string `json:"repository" binding:"required"` // "dono/repositorio"
}

// POST /v1/user/profile/github-integration
// Cria a integração. O secret só é mostrado nesta resposta: configure-o no webhook do GitHub
// (Content type: application/json) junto com webhook_url.
func createGithubIntegration(c *gin.Context) {
	var body githubCreateBody
	if err := c.ShouldBindJSON(&body); err != nil || !repoRegex.MatchString(strings.TrimSpace(body.Repository)) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	secret, err := extra.GenString(40)
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}

	sealed, err := extra.EncryptSecret(secret)
	if err != nil {
		shared.Fail(c, http.StatusInternalServerError, api_errors.ServerError)
		return
	}

	var g tables.GithubIntegration
	err = db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePermPost, tx)
		if err != nil {
			return err
		}

		count, err := db_helpers.CountGithubIntegrations(actor.Profile.ID, tx)
		if err != nil {
			return err
		}
		if count >= maxGithubIntegrations {
			return shared.Err(http.StatusBadRequest, githubLimit)
		}

		g = tables.GithubIntegration{CreatorID: user.ID, ProfileID: actor.Profile.ID, Repository: strings.TrimSpace(body.Repository), SecretToken: sealed, CreatedAt: time.Now()}
		return db_helpers.CreateGithubIntegration(&g, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": g.ID, "repository": g.Repository, "created_at": g.CreatedAt, "secret": secret,
		"webhook_url": fmt.Sprintf("/api/v1/user/profile/github-integration/%d", g.ID)})
}
