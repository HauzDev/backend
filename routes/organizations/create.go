package organizations_routes_group

import (
	"net/http"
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

const (
	tooManyRequests     = 1001 // Limite de pedidos pendentes
	needsSecondFactor   = 1002 // Ative OTP ou passkey para pedir uma organização
	maxPendingOrgByUser = 3
)

// POST /organizations
// Admins criam na hora (e sem a lista de nomes bloqueados); os demais abrem um pedido para um Admin aprovar.
func create(c *gin.Context) {
	var req createRequest
	if c.ShouldBindJSON(&req) != nil || !extra.ValidateUsername(req.Username) ||
		len(req.Name) > 50 || len(req.Bio) > 700 || len(req.Pronouns) > 30 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}

	var org *tables.Organization
	var request tables.OrganizationRequest
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := shared.AuthUser(c, tx)
		if err != nil {
			return err
		}
		admin := db_helpers.IsStaffAdmin(user)
		if !admin && extra.IsUsernameBlocked(req.Username) {
			return shared.Err(http.StatusBadRequest, api_errors.MissingArgs)
		}
		lc := strings.ToLower(req.Username)

		taken, err := db_helpers.ProfileUsernameTaken(lc, tx)
		if err != nil {
			return err
		}
		if taken {
			return shared.Err(http.StatusConflict, api_errors.MissingArgs)
		}
		holder := db_helpers.NameHolder{UserID: user.ID}
		reserved, err := db_helpers.UsernameReserved(lc, holder, tx)
		if err != nil {
			return err
		}
		if reserved {
			return shared.Err(http.StatusConflict, api_errors.MissingArgs)
		}
		if admin {
			org, err = db_helpers.CreateOrganization(user.ID, req.Username, req.Name, req.Bio, req.Pronouns, tx)
			return err
		}

		factors, err := db_helpers.UserSecondFactors(user, tx)
		if err != nil {
			return err
		}
		if len(factors) == 0 {
			return shared.Err(http.StatusForbidden, needsSecondFactor)
		}
		count, err := db_helpers.CountPendingOrganizationRequestsByUsername(lc, tx)
		if err != nil {
			return err
		}
		if count > 0 {
			return shared.Err(http.StatusConflict, api_errors.MissingArgs)
		}
		count, err = db_helpers.CountPendingOrganizationRequestsByUser(user.ID, tx)
		if err != nil {
			return err
		}
		if count >= maxPendingOrgByUser {
			return shared.Err(http.StatusConflict, tooManyRequests)
		}
		request = tables.OrganizationRequest{
			UserID: user.ID, Username: req.Username, LcUsername: lc, Name: req.Name, Bio: req.Bio, Pronoun: req.Pronouns,
			Status: db_enums.RequestStatusPending, CreatedAt: time.Now().UTC(),
		}
		if err := db_helpers.CreateOrganizationRequest(&request, tx); err != nil {
			return err
		}
		return db_helpers.ReserveUsername(lc, holder, tx)
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	if org != nil {
		c.JSON(http.StatusCreated, gin.H{"id": org.ID})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"request_id": request.ID, "status": request.Status})
}
