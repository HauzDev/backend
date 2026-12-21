package moderation_beta_flags_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// GET /moderation/beta-flags (Admin): todas as flags e quantos perfis têm cada uma.
func listBetaFlags(c *gin.Context) {
	out := []gin.H{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin); err != nil {
			return err
		}
		counts, err := db_helpers.CountBetaFlags(tx)
		if err != nil {
			return err
		}
		for _, f := range db_enums.AllBetaFlags {
			out = append(out, gin.H{"flag": f, "count": counts[f]})
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
