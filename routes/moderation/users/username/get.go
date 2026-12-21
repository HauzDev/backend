package moderation_users_username_routes_group

import (
	"net/http"

	db_helpers "hauz.dev/api/db/helpers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	"hauz.dev/api/routes/moderation/guard"
	"hauz.dev/api/routes/shared"
)

// GET /moderation/users/:username (Admin): visão completa de uma conta.
func get(c *gin.Context) {
	var out gin.H
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		if _, err := guard.RequireStaff(c, tx, db_enums.UserRoleAdmin); err != nil {
			return err
		}
		row, err := db_helpers.GetUserRowByUsername(c.Param("username"), tx)
		if err != nil {
			return err
		}
		if row == nil {
			return shared.Err(http.StatusNotFound, guard.TargetNotFound)
		}
		out = guard.UserRowJSON(*row)
		st, err := db_helpers.GetUserModerationStats(row.ID, tx)
		if err != nil {
			return err
		}
		sessions, lastUsed, punishments, activeWarns, posts, reports := st.ActiveSessions, st.LastSeenAt, st.Punishments, st.Warnings, st.Posts, st.ReportsAgainst
		out["active_sessions"] = sessions
		out["last_seen_at"] = lastUsed
		out["punishments"] = punishments
		out["warnings"] = activeWarns
		out["posts"] = posts
		out["reports_against"] = reports
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, out)
}
