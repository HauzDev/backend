package db_helpers

import (
	"math"
	"sort"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
)

// Sinais do Douglas que vêm da telemetria de navegação (DOUGLAS.md, seção 3.1). Sem telemetria
// (flag desligada ou perfil novo) nada daqui existe e todos os termos ficam neutros (seção 12).
//
// O cliente manda um heartbeat a cada ~10 s com tudo o que está visível, então uma postagem com
// heartbeat é uma impressão. Como o tempo só é medido em ticks de 10 s, "passou direto" (< 3 s) é
// uma impressão com um único heartbeat e sem interação; "engajada" é interação ou 2+ heartbeats.

const (
	telemetryFormatWindow  = 60 * 24 * time.Hour
	telemetryIgnoredWindow = 30 * 24 * time.Hour
	telemetrySessionWindow = 6 * time.Hour
	telemetryPresenceDays  = 7
	telemetryMaxImpression = 2000
	formatShrink           = 20.0 // força do encolhimento da taxa por formato (6.4)
	presencePerPersonTicks = 12   // teto de 120 s por pessoa e postagem
)

type douglasTelemetry struct {
	fmtAdj      map[string]float64 // formato -> Fmt, em [-0,7; +0,7]
	ignored     map[uint64]float64 // autor -> impressões ignoradas nos últimos 30 dias (máx. 20)
	temperature float64            // fração das últimas 20 impressões engajadas; -1: sem dados
	fatigued    bool               // rolagem muito mais rápida que o normal (7.3)
	commShare   float64            // atenção desta hora/tipo de dia que vai para comunidades
	friendShare float64            // ... para amigos
	hasHabit    bool
	presence    map[uint64]float64 // postagem -> Pre, em [0, 1]
}

func douglasFormatKey(postType db_enums.PostType, fragments []db_enums.PostFragmentType) string {
	f := string(postType)
	var poll, event, media bool
	for _, t := range fragments {
		switch t {
		case db_enums.PostFragmentPoll:
			poll = true
		case db_enums.PostFragmentEvent:
			event = true
		case db_enums.PostFragmentImage, db_enums.PostFragmentVideo:
			media = true
		}
	}
	if poll {
		f += "+poll"
	}
	if event {
		f += "+event"
	}
	if media {
		f += "+media"
	}
	return f
}

func loadDouglasTelemetry(viewerID uint64, postIDs []uint64, db *gorm.DB) (*douglasTelemetry, error) {
	t := &douglasTelemetry{temperature: -1, fmtAdj: map[string]float64{}, ignored: map[uint64]float64{}, presence: map[uint64]float64{}}
	now := time.Now()

	// Impressões dos últimos 60 dias.
	var imps []struct {
		ID   uint64
		Hb   int
		Last time.Time
	}
	if err := db.Raw(`SELECT target_id AS id, COUNT(*) AS hb, MAX(created_at) AS last FROM telemetry_events
		WHERE profile_id = ? AND event = 'heartbeat' AND target_type = 'post' AND created_at > ?
		GROUP BY target_id ORDER BY last DESC LIMIT ?`, viewerID, now.Add(-telemetryFormatWindow), telemetryMaxImpression).Scan(&imps).Error; err != nil {
		return nil, err
	}
	if len(imps) > 0 {
		ids := make([]uint64, len(imps))
		for i, im := range imps {
			ids[i] = im.ID
		}
		var meta []struct {
			ID        uint64
			Type      db_enums.PostType
			ProfileID uint64
		}
		if err := db.Raw("SELECT id, type, profile_id FROM posts WHERE id IN ?", ids).Scan(&meta).Error; err != nil {
			return nil, err
		}
		var frags []struct {
			PostID uint64
			Type   db_enums.PostFragmentType
		}
		if err := db.Raw("SELECT post_id, type FROM post_fragments WHERE post_id IN ?", ids).Scan(&frags).Error; err != nil {
			return nil, err
		}
		var acted []uint64
		if err := db.Raw(`SELECT post_id FROM post_likes WHERE profile_id = @p AND type = 'UPVOTE' AND post_id IN @ids
			UNION SELECT parent_id FROM posts WHERE profile_id = @p AND type = 'POST' AND deleted = false AND parent_id IN @ids`,
			map[string]any{"p": viewerID, "ids": ids}).Scan(&acted).Error; err != nil {
			return nil, err
		}
		interacted := make(map[uint64]bool, len(acted))
		for _, id := range acted {
			interacted[id] = true
		}
		fragTypes := map[uint64][]db_enums.PostFragmentType{}
		for _, f := range frags {
			fragTypes[f.PostID] = append(fragTypes[f.PostID], f.Type)
		}
		info := make(map[uint64]struct {
			format string
			author uint64
		}, len(meta))
		for _, m := range meta {
			info[m.ID] = struct {
				format string
				author uint64
			}{douglasFormatKey(m.Type, fragTypes[m.ID]), m.ProfileID}
		}

		// Afinidade com o formato: taxa de resposta encolhida para a média do perfil.
		impByFormat, posByFormat := map[string]float64{}, map[string]float64{}
		var impTotal, posTotal, hbTotal float64
		for _, im := range imps {
			m, ok := info[im.ID]
			if !ok {
				continue
			}
			impByFormat[m.format]++
			impTotal++
			hbTotal += float64(im.Hb)
			if interacted[im.ID] {
				posByFormat[m.format]++
				posTotal++
			}
			if im.Hb == 1 && !interacted[im.ID] && now.Sub(im.Last) < telemetryIgnoredWindow && t.ignored[m.author] < 20 {
				t.ignored[m.author]++
			}
		}
		if posTotal > 0 {
			general := posTotal / impTotal
			for f, n := range impByFormat {
				rate := (posByFormat[f] + formatShrink*general) / (n + formatShrink)
				t.fmtAdj[f] = math.Max(-0.7, math.Min(0.7, math.Tanh(math.Log(rate/general))))
			}
		}

		// Temperatura e fadiga da sessão: as últimas 20 impressões das últimas 6 h (já em ordem de recência).
		var session []int
		engaged := 0
		for _, im := range imps {
			if now.Sub(im.Last) > telemetrySessionWindow || len(session) == 20 {
				break
			}
			if _, ok := info[im.ID]; !ok {
				continue
			}
			session = append(session, im.Hb)
			if im.Hb >= 2 || interacted[im.ID] {
				engaged++
			}
		}
		if len(session) >= 5 {
			t.temperature = float64(engaged) / float64(len(session))
		}
		if len(session) >= 10 && impTotal > 0 {
			sum := 0
			for _, hb := range session {
				sum += hb
			}
			t.fatigued = float64(sum)/float64(len(session)) < 0.5*hbTotal/impTotal
		}
	}

	// Hábito: para onde vai a atenção nesta hora (Brasília) e neste tipo de dia.
	local := now.In(brasilia)
	var habit []struct {
		Community bool
		Friend    bool
		N         float64
	}
	if err := db.Raw(`SELECT x.community, x.friend, COUNT(*) AS n FROM (
			SELECT po.community_id IS NOT NULL AS community,
				(po.community_id IS NULL AND EXISTS (SELECT 1 FROM profile_follows a JOIN profile_follows b ON b.follower_id = a.following_id AND b.following_id = a.follower_id AND b.status = 'accepted'
					WHERE a.follower_id = @p AND a.following_id = po.profile_id AND a.status = 'accepted')) AS friend
			FROM telemetry_events t JOIN posts po ON po.id = t.target_id
			WHERE t.profile_id = @p AND t.event = 'heartbeat' AND t.target_type = 'post' AND t.created_at > @since
				AND EXTRACT(HOUR FROM t.created_at AT TIME ZONE 'America/Sao_Paulo') = @hour
				AND (EXTRACT(ISODOW FROM t.created_at AT TIME ZONE 'America/Sao_Paulo') >= 6) = @weekend
		) x GROUP BY x.community, x.friend`,
		map[string]any{"p": viewerID, "since": now.Add(-telemetryFormatWindow), "hour": local.Hour(), "weekend": local.Weekday() == time.Saturday || local.Weekday() == time.Sunday}).Scan(&habit).Error; err != nil {
		return nil, err
	}
	var total, comm, friend float64
	for _, h := range habit {
		total += h.N
		if h.Community {
			comm += h.N
		}
		if h.Friend {
			friend += h.N
		}
	}
	if total >= 10 {
		t.hasHabit, t.commShare, t.friendShare = true, comm/total, friend/total
	}

	// Presença: o tempo que as outras pessoas passaram em cada postagem na última semana.
	var seconds []struct {
		ID uint64
		N  float64
	}
	if err := db.Raw(`SELECT target_id AS id, SUM(LEAST(c, ?)) AS n FROM (
			SELECT target_id, profile_id, COUNT(*) AS c FROM telemetry_events
			WHERE event = 'heartbeat' AND target_type = 'post' AND target_id IN ? AND profile_id <> ? AND created_at > ?
			GROUP BY target_id, profile_id) s GROUP BY target_id`,
		presencePerPersonTicks, postIDs, viewerID, now.AddDate(0, 0, -telemetryPresenceDays)).Scan(&seconds).Error; err != nil {
		return nil, err
	}
	for _, s := range seconds {
		t.presence[s.ID] = 1 - math.Exp(-s.N*10/300)
	}
	return t, nil
}

// douglasReputation: percentil da reputação do autor dentro do pool (2p-1); a verificação soma 0,1.
func douglasReputation(reputations map[uint64]int64) map[uint64]float64 {
	vals := make([]int64, 0, len(reputations))
	for _, r := range reputations {
		vals = append(vals, r)
	}
	sort.Slice(vals, func(i, j int) bool { return vals[i] < vals[j] })
	out := make(map[uint64]float64, len(reputations))
	for id, r := range reputations {
		p := 0.5
		if len(vals) > 1 {
			p = float64(sort.Search(len(vals), func(i int) bool { return vals[i] >= r })) / float64(len(vals)-1)
		}
		out[id] = 2*p - 1
	}
	return out
}
