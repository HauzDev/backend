package user_profile_route_group

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"

	. "hauz.dev/api/db"
	. "hauz.dev/api/extra/errorz"
)

var (
	ProfileExistsCode         = 1001
	ProfileCreateUsernameUsed = 1002
)

type CreateProfileRequest struct {
	Name      string `json:"name" binding:"omitempty,max=50"`
	Username  string `json:"username" binding:"required,min=3,max=21"`
	Bio       string `json:"bio" binding:"omitempty,max=160"`
	Pronouns  string `json:"pronouns" binding:"omitempty,max=30"`
	IsPrivate bool   `json:"is_private"`
}

// POST /v1/user/profile
func createProfile(c *gin.Context) {
	var req CreateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil || !extra.ValidateUsername(req.Username) {
		c.JSON(400, gin.H{"code": api_errors.MissingArgs, "timestamp": extra.GetTime()})
		return
	}
	var db = GetWriteDB()

	var created _db.Profile
	txErr := db.Transaction(func(tx *gorm.DB) error {
		var user, err = db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}
		if user == nil || user.ID == 0 {
			return &TypedTxErr{Status: http.StatusUnauthorized, Code: api_errors.NeedsLogin}
		}

		if !db_helpers.IsStaffAdmin(user) && extra.IsUsernameBlocked(req.Username) {
			return &TypedTxErr{Status: http.StatusBadRequest, Code: api_errors.MissingArgs}
		}

		existingProfile, err := db_helpers.GetProfileByUser(user, tx)
		if err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}
		if existingProfile != nil {
			return &TypedTxErr{Status: http.StatusBadRequest, Code: ProfileExistsCode}
		}

		usernameProfile, err := db_helpers.GetProfileByUsername(req.Username, tx)
		if err != nil || usernameProfile != nil {
			return &TypedTxErr{Status: http.StatusBadRequest, Code: ProfileCreateUsernameUsed}
		}

		reserved, err := db_helpers.UsernameReserved(req.Username, db_helpers.NameHolder{UserID: user.ID}, tx)
		if err != nil {
			return err
		}
		if reserved {
			return &TypedTxErr{Status: http.StatusBadRequest, Code: ProfileCreateUsernameUsed}
		}

		var name *string
		if trimmed := strings.TrimSpace(req.Name); trimmed != "" {
			name = &trimmed
		}
		newProfile := _db.Profile{
			Name:       name,
			Username:   req.Username,
			LcUsername: strings.ToLower(req.Username),
			Bio:        req.Bio,
			Pronoun:    req.Pronouns,
			IsPrivate:  req.IsPrivate,
		}
		if err := db_helpers.CreateProfileRow(&newProfile, tx); err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}

		user.ProfileID = &newProfile.ID
		if err := db_helpers.SaveUser(user, tx); err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}

		if err := db_helpers.GrantWelcomeInvites(user.ID, tx); err != nil {
			return &TypedTxErr{Status: http.StatusInternalServerError, Code: api_errors.ServerError}
		}

		db_helpers.TryNotifyInviteUsed(user.ID, newProfile.ID, tx)

		created = newProfile
		return nil
	})
	if txErr != nil {
		shared.FailErr(c, txErr)
		return
	}
	// Responde só depois do commit.
	c.JSON(http.StatusOK, gin.H{"profile": created})
}
