package user_me

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// GET /user/me/interests: o que a plataforma entende que você gosta.
func getInterests(c *gin.Context) {
	var summary *db_helpers.InterestSummary
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		_, profile, err := shared.AuthProfile(c, tx)
		if err != nil {
			return err
		}
		summary, err = db_helpers.GetInterestSummary(profile.ID, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"retention_days": int(db_helpers.InterestRetention.Hours() / 24),
		"authors":        summary.Authors,
		"communities":    summary.Communities,
		"post_types":     summary.PostTypes,
	})
}
