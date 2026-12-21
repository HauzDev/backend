package moderation_beta_flags_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// PUT /moderation/beta-flags/:flag (Admin): dá a flag a todos os perfis de conta.
func grantBetaFlagToAll(c *gin.Context) {
	flag, ok := guard.BetaFlagParam(c)
	if !ok {
		return
	}
	var count int64
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin)
		if err != nil {
			return err
		}
		if count, err = db_helpers.AddBetaFlagToAll(flag, tx); err != nil {
			return err
		}
		users := int(count)
		return guard.Audit(tx, actor.ID, "beta_flag_granted_to_all", tables.AuditDetails{BetaFlag: string(flag), UserCount: &users})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"affected": count})
}
