package telemetry_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// POST /telemetry/open {items: [...]}
// Responde 204 mesmo quando um alvo não existe ou não é visível, para não revelar o que existe.
func open(c *gin.Context) {
	body, ok := parseTelemetry(c)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		profile, err := telemetryViewer(c, body, tx)
		if err != nil || profile == nil {
			return err
		}
		return saveTelemetry(db_helpers.TelemetryOpen, body.Items, profile, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
