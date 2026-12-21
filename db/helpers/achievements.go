package db_helpers

import (
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	_db "hauz.dev/api/db/tables"
)

// Cada métrica tem quatro metas; o XP cresce com a dificuldade.
var achievementXP = [4]int64{20, 60, 150, 400}

type achievementMetric struct {
	key   string
	goals [4]int64
	// query conta o progresso; todo "?" recebe o ID do perfil.
	query string
}

// Dias com atividade registrada pela telemetria, no fuso de Brasília.
const telemetryDays = "SELECT DISTINCT (created_at AT TIME ZONE 'America/Sao_Paulo')::date AS day FROM telemetry_events WHERE profile_id = ?"

const ownPosts = "FROM posts p WHERE p.profile_id = ? AND p.deleted = false"
const ownFragments = "SELECT COUNT(DISTINCT p.id) FROM posts p JOIN post_fragments f ON f.post_id = p.id WHERE p.profile_id = ? AND p.deleted = false AND f.type "

// Quem entrou com um convite deste perfil.
const invitedUsers = "FROM invites i JOIN users o ON o.id = i.owned_by_id JOIN users u ON u.id = i.used_by_id WHERE o.profile_id = ?"

var achievementMetrics = []achievementMetric{
	{"posts", [4]int64{1, 10, 50, 250}, "SELECT COUNT(*) " + ownPosts + " AND p.parent_id IS NULL AND p.type <> 'REPOST'"},
	{"comments", [4]int64{1, 25, 100, 500}, "SELECT COUNT(*) " + ownPosts + " AND p.parent_id IS NOT NULL AND p.type = 'POST'"},
	{"upvotes", [4]int64{1, 25, 100, 1000}, "SELECT COUNT(*) FROM post_likes l JOIN posts p ON p.id = l.post_id WHERE p.profile_id = ? AND p.deleted = false AND l.profile_id <> ? AND l.type = 'UPVOTE'"},
	{"top_post", [4]int64{5, 20, 50, 200}, "SELECT COALESCE(MAX(n), 0) FROM (SELECT COUNT(*) AS n FROM post_likes l JOIN posts p ON p.id = l.post_id WHERE p.profile_id = ? AND p.deleted = false AND l.profile_id <> ? AND l.type = 'UPVOTE' GROUP BY p.id) t"},
	{"likes_given", [4]int64{1, 50, 250, 1000}, "SELECT COUNT(*) FROM post_likes l JOIN posts p ON p.id = l.post_id WHERE l.profile_id = ? AND p.profile_id <> ? AND l.type = 'UPVOTE'"},
	{"followers", [4]int64{1, 10, 50, 250}, "SELECT COUNT(*) FROM profile_follows WHERE following_id = ? AND status = 'accepted'"},
	{"following", [4]int64{1, 10, 30, 100}, "SELECT COUNT(*) FROM profile_follows WHERE follower_id = ? AND status = 'accepted'"},
	{"mutuals", [4]int64{1, 5, 20, 75}, "SELECT COUNT(*) FROM profile_follows a JOIN profile_follows b ON b.follower_id = a.following_id AND b.following_id = a.follower_id AND b.status = 'accepted' WHERE a.follower_id = ? AND a.status = 'accepted'"},
	{"communities", [4]int64{1, 3, 10, 25}, "SELECT COUNT(*) FROM community_members WHERE profile_id = ? AND status = 'Active'"},
	{"founder", [4]int64{2, 10, 50, 250}, "SELECT COALESCE(MAX(n), 0) FROM (SELECT COUNT(*) AS n FROM communities c JOIN community_members m ON m.community_id = c.id AND m.status = 'Active' WHERE c.owner_id = ? GROUP BY c.id) t"},
	{"polls", [4]int64{1, 5, 20, 75}, ownFragments + "= 'POLL'"},
	{"poll_votes", [4]int64{1, 10, 50, 200}, "SELECT COUNT(*) FROM poll_votes WHERE profile_id = ?"},
	{"events_created", [4]int64{1, 3, 10, 30}, "SELECT COUNT(*) " + ownPosts + " AND p.type = 'EVENT'"},
	{"events_attended", [4]int64{1, 5, 15, 50}, "SELECT COUNT(*) FROM event_attendees WHERE profile_id = ?"},
	{"reposts", [4]int64{1, 10, 50, 200}, "SELECT COUNT(*) " + ownPosts + " AND p.type = 'REPOST'"},
	{"quotes", [4]int64{1, 5, 25, 100}, "SELECT COUNT(*) " + ownPosts + " AND p.type = 'QUOTE'"},
	{"media", [4]int64{1, 10, 50, 200}, ownFragments + "IN ('IMAGE', 'VIDEO', 'FILE')"},
	{"replies_received", [4]int64{1, 25, 100, 500}, "SELECT COUNT(*) FROM posts r JOIN posts p ON p.id = r.parent_id WHERE p.profile_id = ? AND r.profile_id <> ? AND r.type = 'POST' AND r.deleted = false"},
	// Maior sequência de dias seguidos.
	{"streak", [4]int64{3, 7, 30, 100}, "SELECT COALESCE(MAX(n), 0) FROM (SELECT COUNT(*) AS n FROM (SELECT day - (ROW_NUMBER() OVER (ORDER BY day))::int AS grp FROM (" + telemetryDays + ") d) g GROUP BY grp) t"},
	{"days_active", [4]int64{5, 30, 100, 365}, "SELECT COUNT(*) FROM (" + telemetryDays + ") d"},
	{"posts_opened", [4]int64{10, 100, 500, 2000}, "SELECT COUNT(DISTINCT target_id) FROM telemetry_events WHERE profile_id = ? AND target_type = 'post'"},
	{"profiles_visited", [4]int64{5, 25, 100, 300}, "SELECT COUNT(DISTINCT target_id) FROM telemetry_events WHERE profile_id = ? AND target_type = 'profile' AND target_id <> ?"},
	{"communities_visited", [4]int64{3, 10, 30, 100}, "SELECT COUNT(DISTINCT target_id) FROM telemetry_events WHERE profile_id = ? AND target_type = 'community'"},
	{"channels_visited", [4]int64{3, 15, 50, 150}, "SELECT COUNT(DISTINCT target_id) FROM telemetry_events WHERE profile_id = ? AND target_type = 'community_channel'"},
	{"invites", [4]int64{1, 5, 15, 50}, "SELECT COUNT(*) " + invitedUsers},
	{"invited_verified", [4]int64{1, 3, 10, 25}, "SELECT COUNT(*) " + invitedUsers + " AND EXISTS (SELECT 1 FROM profiles v WHERE v.id = u.profile_id AND v.verification <> '')"},
	{"invited_authors", [4]int64{1, 3, 10, 30}, "SELECT COUNT(*) " + invitedUsers + " AND EXISTS (SELECT 1 FROM posts p WHERE p.profile_id = u.profile_id AND p.deleted = false)"},
	{"invited_inviters", [4]int64{1, 3, 10, 25}, "SELECT COUNT(*) " + invitedUsers + " AND EXISTS (SELECT 1 FROM invites n WHERE n.owned_by_id = u.id AND n.used_by_id IS NOT NULL)"},
	// Todos que descendem dos seus convites. UNION (sem ALL) para terminar mesmo com ciclo.
	{"invite_tree", [4]int64{5, 20, 75, 250}, "WITH RECURSIVE tree(id) AS (SELECT u.id " + invitedUsers + " UNION SELECT i.used_by_id FROM invites i JOIN tree t ON i.owned_by_id = t.id WHERE i.used_by_id IS NOT NULL) SELECT COUNT(*) FROM tree"},
}

type Achievement struct {
	Key        string     `json:"key"` // métrica_nível, de 1 a 4
	Metric     string     `json:"metric"`
	Tier       int        `json:"tier"`
	Goal       int64      `json:"goal"`
	XP         int64      `json:"xp"`
	Progress   *int64     `json:"progress,omitempty"` // só para o próprio perfil
	UnlockedAt *time.Time `json:"unlocked_at,omitempty"`
}

// EvaluateAchievements mede o progresso, grava o que acabou de ser alcançado e devolve todas.
func EvaluateAchievements(profileID uint64, data *gorm.DB) ([]Achievement, error) {
	db := getWriteDB(data)
	var rows []_db.ProfileAchievement
	if err := db.Where("profile_id = ?", profileID).Find(&rows).Error; err != nil {
		return nil, err
	}
	unlocked := map[string]time.Time{}
	for _, row := range rows {
		unlocked[row.Key] = row.UnlockedAt
	}
	out := make([]Achievement, 0, len(achievementMetrics)*len(achievementXP))
	var fresh []_db.ProfileAchievement
	now := time.Now()
	for _, metric := range achievementMetrics {
		var args []any
		for _, r := range metric.query {
			if r == '?' {
				args = append(args, profileID)
			}
		}
		var progress int64
		if err := db.Raw(metric.query, args...).Scan(&progress).Error; err != nil {
			return nil, err
		}
		for i, goal := range metric.goals {
			a := Achievement{Key: metric.key + "_" + strconv.Itoa(i+1), Metric: metric.key, Tier: i + 1, Goal: goal, XP: achievementXP[i]}
			value := min(progress, goal)
			a.Progress = &value
			at, done := unlocked[a.Key]
			if !done && progress >= goal {
				at, done = now, true
				fresh = append(fresh, _db.ProfileAchievement{ProfileID: profileID, Key: a.Key, XP: a.XP, UnlockedAt: now})
			}
			if done {
				a.UnlockedAt = &at
				a.Progress = &goal
			}
			out = append(out, a)
		}
	}
	if len(fresh) > 0 {
		if err := db.Clauses(clause.OnConflict{DoNothing: true}).Omit("Profile").Create(&fresh).Error; err != nil {
			return nil, err
		}
	}
	return out, nil
}

// achievementsXP soma o XP das conquistas já desbloqueadas.
func achievementsXP(profileID uint64, db *gorm.DB) (int64, error) {
	var total int64
	err := db.Model(&_db.ProfileAchievement{}).Select("COALESCE(SUM(xp), 0)").Where("profile_id = ?", profileID).Scan(&total).Error
	return total, err
}
