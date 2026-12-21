package communities_name_mod_reports_routes_group

import (
	"net/http"

	communities_mod_common "hauz.dev/api/routes/communities/name/mod/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// PATCH /communities/:name/mod/reports/:id {status, note}
// Trata só a fila da comunidade: a denúncia continua aberta para a moderação da plataforma.
func handleCommunityReport(c *gin.Context) {
	id, ok := shared.ParamID(c, "id", communities_mod_common.ModTargetNotFound)
	if !ok {
		return
	}
	var body shared.HandleReportBody
	if c.ShouldBindJSON(&body) != nil || !body.Valid() {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, _, community, err := communities_mod_common.RequireCommunityPerm(c, tx, db_enums.CommunityPermPostDelete)
		if err != nil {
			return err
		}
		affected, err := db_helpers.UpdateCommunityReportStatus(id, community.ID, body.Status, body.Note, tx)
		if err != nil {
			return err
		}
		if affected == 0 {
			return shared.Err(http.StatusNotFound, communities_mod_common.ModTargetNotFound)
		}
		return db_helpers.CommunityAudit(tx, community.ID, user.ID, communities_mod_common.AuditReportHandled, tables.AuditDetails{ReportID: &id, Status: string(body.Status)})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
