package moderation_routes_group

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

// POST /moderation/reputation (Admin): recalcula a reputação de todos os perfis sem esperar o
// cálculo diário.
func recalculateReputation(c *gin.Context) {
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		actor, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin)
		if err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "reputation_recalculated", tables.AuditDetails{})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	// Fora da transação: são muitos perfis, e cada um já é gravado sozinho.
	n, err := db_helpers.RecalculateAllReputations(nil)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"recalculated": n})
}
