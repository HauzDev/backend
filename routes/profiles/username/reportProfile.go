package profiles_username_route_group

import (
	"net/http"

	profiles_username_common "hauz.dev/api/routes/profiles/username/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

// POST /profiles/:username/report {reason, details}
func reportProfile(c *gin.Context) {
	body, ok := shared.BindReport(c)
	if !ok {
		return
	}
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, profile, err := shared.AuthProfile(c, tx)
		if err != nil {
			return err
		}
		target, err := db_helpers.GetProfileByUsername(c.Param("username"), tx)
		if err != nil {
			return err
		}
		if target == nil {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
		if target.ID == profile.ID {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		return shared.CreateReport(&tables.Report{
			ReporterID: user.ID, TargetType: db_enums.ReportTargetProfile, ProfileID: target.ID,
			Reason: body.Reason, Details: body.Details,
		}, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
