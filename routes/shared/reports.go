package shared

import (
	_dbh "hauz.dev/api/db/helpers"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
)

const alreadyReported = 1002 // Você já tem uma denúncia em aberto para esse alvo

type ReportBody struct {
	Reason  db_enums.ReportReason `json:"reason"`
	Details string                `json:"details"`
}

func BindReport(c *gin.Context) (ReportBody, bool) {
	var body ReportBody
	if c.ShouldBindJSON(&body) != nil || !body.Reason.Valid() || utf8.RuneCountInString(body.Details) > 1000 {
		Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return body, false
	}
	return body, true
}

// CreateReport grava a denúncia, recusando uma segunda em aberto do mesmo usuário para o mesmo alvo.
func CreateReport(report *_db.Report, tx *gorm.DB) error {
	// Trava por denunciante, para duas requisições simultâneas não criarem duas denúncias.
	if err := _dbh.LockReporter(report.ReporterID, tx); err != nil {
		return err
	}
	n, err := _dbh.CountOpenReportsForTarget(report, tx)
	if err != nil {
		return err
	}
	if n > 0 {
		return Err(http.StatusConflict, alreadyReported)
	}
	report.Status = db_enums.ReportStatusOpen
	report.CommunityStatus = db_enums.ReportStatusOpen
	report.CreatedAt = time.Now()
	return _dbh.InsertReport(report, tx)
}

// LoadReportTargets preenche o perfil e a postagem denunciados (mesmo se já removida).
func LoadReportTargets(reports []_db.Report, tx *gorm.DB) error {
	for i := range reports {
		profile, err := _dbh.GetProfileRow(reports[i].ProfileID, tx)
		if err != nil {
			return err
		}
		if profile.ID != 0 {
			reports[i].Profile = profile
		}
		if reports[i].PostID == nil {
			continue
		}
		post, err := _dbh.GetPostWithFragments(*reports[i].PostID, tx)
		if err != nil {
			return err
		}
		if post.ID != 0 {
			reports[i].Post = post
		}
	}
	return nil
}

// LoadReportAuthors preenche quem denunciou e quem decidiu. Só para a moderação da plataforma.
func LoadReportAuthors(reports []_db.Report, tx *gorm.DB) error {
	for i := range reports {
		reporter, err := _dbh.GetProfileByUserID(reports[i].ReporterID, tx)
		if err != nil {
			return err
		}
		if reporter.ID != 0 {
			reports[i].Reporter = reporter
		}
		if reports[i].HandledByID == nil {
			continue
		}
		handler, err := _dbh.GetProfileByUserID(*reports[i].HandledByID, tx)
		if err != nil {
			return err
		}
		if handler.ID != 0 {
			reports[i].HandledBy = handler
		}
	}
	return nil
}

type HandleReportBody struct {
	Status db_enums.ReportStatus `json:"status"`
	Note   string                `json:"note"`
}

func (b HandleReportBody) Valid() bool {
	return (b.Status == db_enums.ReportStatusResolved || b.Status == db_enums.ReportStatusDismissed) && utf8.RuneCountInString(b.Note) <= 1000
}
