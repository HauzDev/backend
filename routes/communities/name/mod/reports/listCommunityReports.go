package communities_name_mod_reports_routes_group

import (
	"net/http"
	"strings"

	communities_mod_common "hauz.dev/api/routes/communities/name/mod/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/routes/shared"
)

// GET /communities/:name/mod/reports?status=OPEN (denúncias de postagens da comunidade)
func listCommunityReports(c *gin.Context) {
	status := db_enums.ReportStatus(strings.ToUpper(c.DefaultQuery("status", string(db_enums.ReportStatusOpen))))
	page, limit := shared.Page(c)
	reports := []tables.Report{}
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		_, _, community, err := communities_mod_common.RequireCommunityPerm(c, tx, db_enums.CommunityPermPostDelete)
		if err != nil {
			return err
		}
		reports, err = db_helpers.ListCommunityReportsByStatus(community.ID, status, page, limit, tx)
		if err != nil {
			return err
		}
		return shared.LoadReportTargets(reports, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	// Moderadores de comunidade não veem quem denunciou.
	for i := range reports {
		reports[i].ReporterID = 0
		reports[i].HandledByID = nil
		reports[i].Note = ""
	}
	c.JSON(http.StatusOK, reports)
}
