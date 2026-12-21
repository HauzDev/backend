package db_helpers

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	// Cada heartbeat equivale a ~10 s de permanência; 6 heartbeats (1 min) valem 0,3 ponto.
	affinityHeartbeatWeight = 0.05
	// Teto por alvo por dia (15 min), para uma aba esquecida aberta não dominar o feed.
	affinityDailyHeartbeatCap = 90
	// Quantos autores/comunidades entram na ordenação do feed.
	affinityFeedLimit = 50
	// Peso da afinidade frente às curtidas no desempate do feed.
	affinityAuthorFactor    = 1.0
	affinityCommunityFactor = 1.0
)

// Affinity é a afinidade normalizada do perfil (0 a 1) com autores e comunidades.
type Affinity struct {
	Authors     map[uint64]float64
	Communities map[uint64]float64
}

func (a *Affinity) empty() bool {
	return a == nil || (len(a.Authors) == 0 && len(a.Communities) == 0)
}

func decaySQL(col string) string {
	return fmt.Sprintf("POWER(0.5, EXTRACT(EPOCH FROM (now() - %s))::float8 / %d)", col, interestHalfLifeDays*86400)
}

// GetAffinity junta os sinais explícitos (interest_events) e o tempo de permanência da telemetria
// (telemetry_events) numa pontuação por autor e por comunidade, com meia-vida de 30 dias.
// Sinais negativos (bloqueio, descurtida, denúncia) puxam a pontuação para baixo; só entra quem ficou positivo.
func GetAffinity(profileID uint64, data *gorm.DB) (*Affinity, error) {
	db := getReadDB(data)
	since := time.Now().Add(-InterestRetention)
	weight := interestScoreSQL() // SUM(peso * decaimento) sobre e.*

	type row struct {
		Dim   string
		ID    uint64
		Score float64
	}
	// Telemetria: heartbeats por alvo e dia (com teto), convertidos para autor/comunidade.
	dwell := fmt.Sprintf(`
		SELECT t.target_type, t.target_id, t.day, LEAST(t.hb, %d) * %v * %s AS score FROM (
			SELECT target_type, target_id, date_trunc('day', created_at) AS day, COUNT(*) AS hb
			FROM telemetry_events
			WHERE profile_id = @p AND event = 'heartbeat' AND created_at > @since AND target_type IN ('post','profile','community','community_channel')
			GROUP BY target_type, target_id, date_trunc('day', created_at)
		) t`, affinityDailyHeartbeatCap, affinityHeartbeatWeight, decaySQL("t.day"))

	query := `
		SELECT 'author' AS dim, e.author_id AS id, ` + weight + ` AS score
		FROM interest_events e WHERE e.profile_id = @p AND e.created_at > @since AND e.author_id IS NOT NULL GROUP BY e.author_id
		UNION ALL
		SELECT 'community', e.community_id, ` + weight + `
		FROM interest_events e WHERE e.profile_id = @p AND e.created_at > @since AND e.community_id IS NOT NULL GROUP BY e.community_id
		UNION ALL
		SELECT 'author', x.id, SUM(x.score) FROM (
			SELECT d.target_id AS id, d.score FROM (` + dwell + `) d WHERE d.target_type = 'profile'
			UNION ALL
			SELECT po.profile_id, d.score FROM (` + dwell + `) d JOIN posts po ON po.id = d.target_id WHERE d.target_type = 'post'
		) x GROUP BY x.id
		UNION ALL
		SELECT 'community', x.id, SUM(x.score) FROM (
			SELECT d.target_id AS id, d.score FROM (` + dwell + `) d WHERE d.target_type = 'community'
			UNION ALL
			SELECT ch.community_id, d.score FROM (` + dwell + `) d JOIN community_channels ch ON ch.id = d.target_id WHERE d.target_type = 'community_channel'
			UNION ALL
			SELECT po.community_id, d.score FROM (` + dwell + `) d JOIN posts po ON po.id = d.target_id WHERE d.target_type = 'post' AND po.community_id IS NOT NULL
		) x GROUP BY x.id`

	var rows []row
	if err := db.Raw(query, map[string]interface{}{"p": profileID, "since": since}).Scan(&rows).Error; err != nil {
		return nil, err
	}
	sums := map[string]map[uint64]float64{"author": {}, "community": {}}
	for _, r := range rows {
		sums[r.Dim][r.ID] += r.Score
	}
	normalize := func(m map[uint64]float64) map[uint64]float64 {
		var max float64
		for _, v := range m {
			if v > max {
				max = v
			}
		}
		out := map[uint64]float64{}
		if max <= 0 {
			return out
		}
		type kv struct {
			id uint64
			v  float64
		}
		var top []kv
		for id, v := range m {
			if v > 0 {
				top = append(top, kv{id, v})
			}
		}
		for i := 0; i < len(top); i++ { // seleção parcial dos maiores
			for j := i + 1; j < len(top); j++ {
				if top[j].v > top[i].v {
					top[i], top[j] = top[j], top[i]
				}
			}
			if i+1 >= affinityFeedLimit {
				top = top[:i+1]
				break
			}
		}
		for _, e := range top {
			out[e.id] = e.v / max
		}
		return out
	}
	return &Affinity{Authors: normalize(sums["author"]), Communities: normalize(sums["community"])}, nil
}

// orderExpr devolve a expressão SQL de afinidade de uma postagem (0 quando não há sinais).
func (a *Affinity) orderExpr() clause.Expr {
	if a.empty() {
		return clause.Expr{SQL: "0"}
	}
	var sb strings.Builder
	var vars []interface{}
	sb.WriteString("(")
	part := func(col string, m map[uint64]float64, factor float64) {
		if len(m) == 0 {
			sb.WriteString("0")
			return
		}
		sb.WriteString("CASE " + col)
		for id, v := range m {
			sb.WriteString(" WHEN ? THEN ?")
			vars = append(vars, id, v*factor)
		}
		sb.WriteString(" ELSE 0 END")
	}
	part("posts.profile_id", a.Authors, affinityAuthorFactor)
	sb.WriteString(" + ")
	// COALESCE: posts fora de comunidade têm community_id NULL.
	if len(a.Communities) == 0 {
		sb.WriteString("0")
	} else {
		sb.WriteString("CASE COALESCE(posts.community_id, 0)")
		for id, v := range a.Communities {
			sb.WriteString(" WHEN ? THEN ?")
			vars = append(vars, id, v*affinityCommunityFactor)
		}
		sb.WriteString(" ELSE 0 END")
	}
	sb.WriteString(")")
	return clause.Expr{SQL: sb.String(), Vars: vars}
}
