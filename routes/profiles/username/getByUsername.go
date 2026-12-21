package profiles_username_route_group

import (
	"net/http"

	profiles_username_common "hauz.dev/api/routes/profiles/username/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/routes/shared"
)

// GET /profiles/:username
func getByUsername(c *gin.Context) {
	username := c.Param("username")
	if !extra.ValidateUsername(username) {
		shared.Fail(c, http.StatusBadRequest, profiles_username_common.ProfileNotFound)
		return
	}

	var profile *tables.Profile
	var blockedByYou, blocksYou bool
	var followers, following, affiliates int64
	var reputation int64
	var appID *uint64
	presence := db_helpers.PresenceOffline
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		var err error
		profile, err = db_helpers.GetProfileByUsername(username, tx)
		if err != nil || profile == nil || profile.ID == 0 {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
		if followers, following, err = db_helpers.CountProfileFollows(profile.ID, tx); err != nil {
			return err
		}
		if affiliates, err = db_helpers.CountAffiliatedProfiles(profile.ID, tx); err != nil {
			return err
		}
		user, _ := db_helpers.GetAuthedUserFromContext(c, tx)
		// App só puxa quem interagiu com ele ou divide uma comunidade com ele; o resto é 404.
		if user != nil && user.IsApp && user.ProfileID != nil && !db_helpers.AppCanSeeProfile(*user.ProfileID, profile.ID, tx) {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}
		// Perfil de app: o front redireciona /u/:username para /apps/:id.
		if profileApp, err := db_helpers.GetAppByProfileID(profile.ID, tx); err != nil {
			return err
		} else if profileApp != nil {
			appID = &profileApp.ID
		}
		// Informa os bloqueios entre quem busca e o perfil buscado.
		if user != nil && user.ProfileID != nil {
			var err error
			if blockedByYou, err = db_helpers.HasBlocked(*user.ProfileID, profile.ID, tx); err != nil {
				return err
			}
			if blocksYou, err = db_helpers.HasBlocked(profile.ID, *user.ProfileID, tx); err != nil {
				return err
			}
		}
		// Presença só para quem está logado e sem bloqueio entre os dois.
		if user != nil && user.ID != 0 && !blockedByYou && !blocksYou {
			online, err := db_helpers.OnlinePresences([]uint64{profile.ID}, tx)
			if err != nil {
				return err
			}
			if status := online[profile.ID]; status != "" {
				presence = status
			}
		}
		if db_helpers.IsStaffAdmin(user) {
			reputation, err = db_helpers.GetProfileReputation(profile.ID, tx)
			return err
		}
		// Organização suspensa some para o público; os próprios membros ainda a veem.
		org, err := db_helpers.GetOrganizationByProfile(*profile, tx)
		if err != nil {
			return err
		}
		if org != nil && org.IsSuspended() {
			member := false
			if user != nil && user.ID != 0 {
				if member, err = db_helpers.IsUserOrganizationMember(user, org, tx); err != nil {
					return err
				}
			}
			if !member {
				return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
			}
		}
		reputation, err = db_helpers.GetProfileReputation(profile.ID, tx)
		return err
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, struct {
		tables.Profile
		FollowersCount  int64   `json:"followers_count"`
		FollowingCount  int64   `json:"following_count"`
		AffiliatesCount int64   `json:"affiliates_count,omitempty"`
		Reputation      int64   `json:"reputation"`
		BlockedByYou    bool    `json:"blocked_by_you"`
		BlocksYou       bool    `json:"blocks_you"`
		Presence        string  `json:"presence"`
		AppID           *uint64 `json:"app_id,omitempty"`
	}{Profile: *profile, FollowersCount: followers, FollowingCount: following, AffiliatesCount: affiliates, Reputation: reputation, BlockedByYou: blockedByYou, BlocksYou: blocksYou, Presence: presence, AppID: appID})
}
