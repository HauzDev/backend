package moderation_users_username_punishments_routes_group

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
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// POST /moderation/users/:username/punishments
// SUSPEND exige duration_minutes; BAN é permanente e exige cargo de Admin.
func punish(c *gin.Context) {
	var body guard.PunishBody
	if c.ShouldBindJSON(&body) != nil || (body.Type == db_enums.PunishmentSuspend) != (body.Duration > 0) {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	var punishment tables.UserPunishment
	var email string
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		min := db_enums.UserRoleModerator
		if body.Type == db_enums.PunishmentBan {
			min = db_enums.UserRoleAdmin
		}
		actor, err := guard.RequireStaff(c, tx, min)
		if err != nil {
			return err
		}
		target, profile, err := guard.TargetUser(actor, c.Param("username"), tx)
		if err != nil {
			return err
		}
		email = target.Email
		now := time.Now()
		punishment = tables.UserPunishment{UserID: target.ID, PunishedBy: actor.ID, Level: tables.UserPunishmentLevel(body.Level), Reason: body.Reason, Type: body.Type, CreatedAt: now}
		if body.Duration > 0 {
			until := now.Add(time.Duration(body.Duration) * time.Minute)
			punishment.ExpiresAt = &until
		}
		if err := db_helpers.CreateUserPunishment(&punishment, tx); err != nil {
			return err
		}
		if body.Type == db_enums.PunishmentWarn {
			if err := db_helpers.Notify(profile.ID, db_enums.NotificationModeration, nil, nil, tables.NotificationDetails{Action: "warn"}, tx); err != nil {
				return err
			}
		} else if err := db_helpers.DeleteUserSessions(target.ID, tx); err != nil {
			return err
		}
		return guard.Audit(tx, actor.ID, "user_"+strings.ToLower(string(body.Type)), tables.AuditDetails{TargetUserID: &target.ID, TargetUsername: profile.Username, PunishmentID: &punishment.ID, Reason: body.Reason, DurationMinutes: &body.Duration})
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	if punishment.Type != db_enums.PunishmentWarn {
		go shared.SendSuspensionNotice(email, punishment.Reason, punishment.ExpiresAt)
	}
	c.JSON(http.StatusCreated, punishment)
}
