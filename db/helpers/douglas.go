package db_helpers

import (
	"database/sql"
	"math"
	"sort"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	. "hauz.dev/api/db/tables"
)

// Douglas: o algoritmo dos feeds (ver DOUGLAS.md). Só usa metadados e comportamento, nunca o conteúdo.
// Este arquivo escolhe, pontua e ordena as candidatas; quem monta o pool (seção 2) e aplica os filtros
// duros de SQL (seção 5) são BuildFeedTab e BuildCommunityFeedWithAccess.

const (
	douglasPoolSize = 400
	// Abaixo disto o perfil ainda não tem histórico para aprender (partida a fria, seção 12.1).
	douglasColdSignals = 30
	douglasReturnAfter = 6 * time.Hour
)

// douglasParams é a tabela da seção 2.5.
type douglasParams struct {
	tau          float64 // meia-vida do frescor, em horas
	wAut, wCom   float64
	perAuthor    int
	perCommunity int
	explore      float64
}

var (
	douglasGeneral     = douglasParams{18, 1.0, 1.0, 2, 4, 0.20}
	douglasFollowing   = douglasParams{24, 1.2, 0.3, 2, 4, 0.15}
	douglasFriends     = douglasParams{36, 1.3, 0.3, 3, 4, 0.10}
	douglasCommunities = douglasParams{30, 0.8, 1.3, 2, 5, 0.20}
	// Feed de uma comunidade ou canal: todas as candidatas têm a mesma, então os sinais de comunidade não valem.
	douglasScoped = douglasParams{30, 0.8, 0, 2, 10, 0.20}
)

func douglasParamsFor(tab string) douglasParams {
	switch tab {
	case FeedFollowing:
		return douglasFollowing
	case FeedFriends:
		return douglasFriends
	case FeedCommunities:
		return douglasCommunities
	}
	return douglasGeneral
}

type douglasRel struct {
	follow, followsMe, bestFriend, bestFriendMe bool
}

func (r douglasRel) base() float64 {
	switch {
	case r.bestFriend && r.bestFriendMe:
		return 5
	case r.bestFriend:
		return 4
	case r.follow && r.followsMe:
		return 3
	case r.follow:
		return 2
	}
	return 0
}

type douglasSignals struct {
	rel                         map[uint64]douglasRel
	up, down, comments, reposts map[uint64]float64
	soc                         map[uint64]float64
	recLikes, recComments       map[uint64]float64
	negAuthor, negCommunity     map[uint64]float64
	n24Author, n24Comm          map[uint64]float64
	lastAuthor, lastComm        map[uint64]time.Time
	seenAt                      map[uint64]time.Time
	myVote                      map[uint64]string
	newActivity                 map[uint64]float64
	tele                        *douglasTelemetry
	cold                        bool
	absent                      bool
}

type douglasIDN struct {
	ID uint64
	N  float64
}

func douglasMap(rows []douglasIDN) map[uint64]float64 {
	m := make(map[uint64]float64, len(rows))
	for _, r := range rows {
		m[r.ID] = r.N
	}
	return m
}

func nonEmpty(ids []uint64) []uint64 {
	if len(ids) == 0 {
		return []uint64{0}
	}
	return ids
}

func uniqueIDs(ids []uint64) []uint64 {
	seen := make(map[uint64]bool, len(ids))
	out := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// loadDouglasSignals lê, em lote (nunca uma consulta por postagem), tudo o que a pontuação precisa.
func loadDouglasSignals(viewerID uint64, posts []Post, seenMode bool, db *gorm.DB) (*douglasSignals, error) {
	s := &douglasSignals{}
	postIDs := make([]uint64, 0, len(posts))
	authors := make([]uint64, 0, len(posts))
	comms := make([]uint64, 0)
	for i := range posts {
		postIDs = append(postIDs, posts[i].ID)
		authors = append(authors, posts[i].ProfileID)
		if posts[i].CommunityID != nil {
			comms = append(comms, *posts[i].CommunityID)
		}
	}
	postIDs, authors, comms = nonEmpty(uniqueIDs(postIDs)), nonEmpty(uniqueIDs(authors)), nonEmpty(uniqueIDs(comms))
	now := time.Now()
	since30 := now.AddDate(0, 0, -30)
	since14 := now.AddDate(0, 0, -14)

	// Relações com os autores, nos dois sentidos.
	var follows []ProfileFollow
	if err := db.Where("status = 'accepted' AND ((follower_id = ? AND following_id IN ?) OR (following_id = ? AND follower_id IN ?))", viewerID, authors, viewerID, authors).Find(&follows).Error; err != nil {
		return nil, err
	}
	s.rel = map[uint64]douglasRel{}
	for _, f := range follows {
		if f.FollowerID == viewerID {
			r := s.rel[f.FollowingID]
			r.follow, r.bestFriend = true, f.IsBestFriend
			s.rel[f.FollowingID] = r
		} else {
			r := s.rel[f.FollowerID]
			r.followsMe, r.bestFriendMe = true, f.IsBestFriend
			s.rel[f.FollowerID] = r
		}
	}

	// Engajamento da postagem.
	var votes []struct {
		ID       uint64
		Up, Down float64
	}
	// Sem o voto do próprio autor: senão ele se curtia para subir a qualidade da própria postagem (como na reputação).
	if err := db.Raw("SELECT l.post_id AS id, SUM(CASE WHEN l.type = 'UPVOTE' THEN 1 ELSE 0 END) AS up, SUM(CASE WHEN l.type = 'DOWNVOTE' THEN 1 ELSE 0 END) AS down FROM post_likes l JOIN posts p ON p.id = l.post_id WHERE l.post_id IN ? AND l.profile_id <> p.profile_id GROUP BY l.post_id", postIDs).Scan(&votes).Error; err != nil {
		return nil, err
	}
	s.up, s.down = map[uint64]float64{}, map[uint64]float64{}
	for _, v := range votes {
		s.up[v.ID], s.down[v.ID] = v.Up, v.Down
	}
	var rows []douglasIDN
	if err := db.Raw("SELECT parent_id AS id, COUNT(*) AS n FROM posts WHERE parent_id IN ? AND type = 'POST' AND deleted = false GROUP BY parent_id", postIDs).Scan(&rows).Error; err != nil {
		return nil, err
	}
	s.comments = douglasMap(rows)
	rows = nil
	if err := db.Raw("SELECT parent_id AS id, COUNT(*) AS n FROM posts WHERE parent_id IN ? AND type = 'REPOST' AND deleted = false GROUP BY parent_id", postIDs).Scan(&rows).Error; err != nil {
		return nil, err
	}
	s.reposts = douglasMap(rows)

	// Prova social: quem eu sigo curtiu (melhor amigo 1, amigo 0,7, seguido 0,4).
	var likers []struct {
		ID     uint64
		Best   bool
		Mutual bool
	}
	if err := db.Raw(`SELECT l.post_id AS id, f.is_best_friend AS best,
			EXISTS (SELECT 1 FROM profile_follows r WHERE r.follower_id = l.profile_id AND r.following_id = ? AND r.status = 'accepted') AS mutual
		FROM post_likes l JOIN profile_follows f ON f.following_id = l.profile_id AND f.follower_id = ? AND f.status = 'accepted'
		WHERE l.post_id IN ? AND l.type = 'UPVOTE'`, viewerID, viewerID, postIDs).Scan(&likers).Error; err != nil {
		return nil, err
	}
	s.soc = map[uint64]float64{}
	for _, l := range likers {
		w := 0.4
		if l.Best {
			w = 1
		} else if l.Mutual {
			w = 0.7
		}
		s.soc[l.ID] += w
	}

	// Reciprocidade: o autor interagiu comigo nos últimos 30 dias.
	rows = nil
	if err := db.Raw("SELECT l.profile_id AS id, COUNT(*) AS n FROM post_likes l JOIN posts mp ON mp.id = l.post_id WHERE mp.profile_id = ? AND l.profile_id IN ? AND l.type = 'UPVOTE' AND l.created_at > ? GROUP BY l.profile_id", viewerID, authors, since30).Scan(&rows).Error; err != nil {
		return nil, err
	}
	s.recLikes = douglasMap(rows)
	rows = nil
	if err := db.Raw("SELECT c.profile_id AS id, COUNT(*) AS n FROM posts c JOIN posts mp ON mp.id = c.parent_id WHERE mp.profile_id = ? AND c.profile_id IN ? AND c.type = 'POST' AND c.deleted = false AND c.created_at > ? GROUP BY c.profile_id", viewerID, authors, since30).Scan(&rows).Error; err != nil {
		return nil, err
	}
	s.recComments = douglasMap(rows)

	tele, err := loadDouglasTelemetry(viewerID, postIDs, db)
	if err != nil {
		return nil, err
	}
	s.tele = tele

	// Rejeição acumulada (dislike e denúncias), com meia-vida de 30 dias.
	var negs []struct {
		AuthorID    *uint64
		CommunityID *uint64
		Kind        string
		CreatedAt   time.Time
	}
	if err := db.Raw("SELECT author_id, community_id, kind, created_at FROM interest_events WHERE profile_id = ? AND kind IN ('dislike','post_report','profile_report') AND created_at > ? AND (author_id IN ? OR community_id IN ?)", viewerID, now.Add(-InterestRetention), authors, comms).Scan(&negs).Error; err != nil {
		return nil, err
	}
	rawAuthor, rawComm := map[uint64]float64{}, map[uint64]float64{}
	for _, n := range negs {
		w := 10.0
		if n.Kind == InterestDislike {
			w = 4
		}
		w *= math.Pow(0.5, now.Sub(n.CreatedAt).Hours()/24/interestHalfLifeDays)
		if n.AuthorID != nil {
			rawAuthor[*n.AuthorID] += w
		}
		if n.CommunityID != nil {
			rawComm[*n.CommunityID] += w
		}
	}
	for id, n := range tele.ignored { // impressões ignoradas pesam 0,15 cada (6.12)
		rawAuthor[id] += 0.15 * n
	}
	s.negAuthor, s.negCommunity = map[uint64]float64{}, map[uint64]float64{}
	for id, v := range rawAuthor {
		s.negAuthor[id] = math.Tanh(v / 6)
	}
	for id, v := range rawComm {
		s.negCommunity[id] = math.Tanh(v / 6)
	}

	// Fadiga (vistas nas últimas 24 h) e dívida de exposição (última vez que vi o autor/comunidade).
	var hist []struct {
		AuthorID    uint64
		CommunityID *uint64
		At          time.Time
	}
	if err := db.Raw("SELECT po.profile_id AS author_id, po.community_id AS community_id, h.at AS at FROM profile_post_histories h JOIN posts po ON po.id = h.post_id WHERE h.profile_id = ? AND h.at > ? AND (po.profile_id IN ? OR po.community_id IN ?)", viewerID, since14, authors, comms).Scan(&hist).Error; err != nil {
		return nil, err
	}
	s.n24Author, s.n24Comm = map[uint64]float64{}, map[uint64]float64{}
	s.lastAuthor, s.lastComm = map[uint64]time.Time{}, map[uint64]time.Time{}
	for _, h := range hist {
		if h.At.After(s.lastAuthor[h.AuthorID]) {
			s.lastAuthor[h.AuthorID] = h.At
		}
		recent := now.Sub(h.At) < 24*time.Hour
		if recent {
			s.n24Author[h.AuthorID]++
		}
		if h.CommunityID != nil {
			if h.At.After(s.lastComm[*h.CommunityID]) {
				s.lastComm[*h.CommunityID] = h.At
			}
			if recent {
				s.n24Comm[*h.CommunityID]++
			}
		}
	}

	var signals int64
	if err := db.Raw("SELECT COUNT(*) FROM interest_events WHERE profile_id = ?", viewerID).Scan(&signals).Error; err != nil {
		return nil, err
	}
	s.cold = signals < douglasColdSignals
	var last sql.NullTime // MAX sem linhas é NULL
	if err := db.Raw("SELECT MAX(created_at) FROM telemetry_events WHERE profile_id = ?", viewerID).Scan(&last).Error; err != nil {
		return nil, err
	}
	s.absent = last.Valid && now.Sub(last.Time) > douglasReturnAfter

	if seenMode {
		var seen []struct {
			PostID uint64
			At     time.Time
		}
		if err := db.Raw("SELECT post_id, at FROM profile_post_histories WHERE profile_id = ? AND post_id IN ?", viewerID, postIDs).Scan(&seen).Error; err != nil {
			return nil, err
		}
		s.seenAt = map[uint64]time.Time{}
		for _, h := range seen {
			s.seenAt[h.PostID] = h.At
		}
		var mine []struct {
			PostID uint64
			Type   string
		}
		if err := db.Raw("SELECT post_id, type FROM post_likes WHERE profile_id = ? AND post_id IN ?", viewerID, postIDs).Scan(&mine).Error; err != nil {
			return nil, err
		}
		s.myVote = map[uint64]string{}
		for _, m := range mine {
			s.myVote[m.PostID] = m.Type
		}
		rows = nil
		if err := db.Raw("SELECT c.parent_id AS id, COUNT(*) AS n FROM posts c JOIN profile_post_histories h ON h.post_id = c.parent_id AND h.profile_id = ? WHERE c.parent_id IN ? AND c.deleted = false AND c.created_at > h.at GROUP BY c.parent_id", viewerID, postIDs).Scan(&rows).Error; err != nil {
			return nil, err
		}
		s.newActivity = douglasMap(rows)
	}
	return s, nil
}

type douglasTerm struct {
	name  string
	value float64
}

type douglasItem struct {
	post      Post
	author    uint64
	comm      uint64
	format    string
	origin    string
	s         float64 // pontuação (S, ou R na camada de vistas)
	opn       float64
	rel       douglasRel
	rec       float64
	explore   bool // elegível à cota de exploração
	deferred  bool // rajada: só entra se faltar candidata
	terms     []douglasTerm
	seenLayer bool
}

func douglasFormat(p *Post) string {
	types := make([]db_enums.PostFragmentType, len(p.Fragments))
	for i := range p.Fragments {
		types[i] = p.Fragments[i].Type
	}
	return douglasFormatKey(p.Type, types)
}

func sigmoid(z float64) float64 { return 1 / (1 + math.Exp(-z)) }

// douglasOpenLoops é o Opn (6.8): enquete aberta e evento próximo. Evento que passou há mais de 24 h sai (5.11).
func douglasOpenLoops(p *Post, now time.Time) (opn float64, stale bool) {
	for i := range p.Fragments {
		f := &p.Fragments[i]
		switch f.Type {
		case db_enums.PostFragmentPoll:
			if f.EndsAt == nil || f.EndsAt.After(now) {
				v := 0.6
				if f.EndsAt != nil && f.EndsAt.Sub(now) < 24*time.Hour {
					v = 0.9
				}
				opn = math.Max(opn, v)
			}
		case db_enums.PostFragmentEvent:
			if f.StartsAt == nil {
				continue
			}
			if now.Sub(*f.StartsAt) > 24*time.Hour {
				stale = true
			} else if f.StartsAt.After(now) && f.StartsAt.Sub(now) < 7*24*time.Hour {
				opn = math.Max(opn, 0.5)
			}
		}
	}
	return math.Min(opn, 1), stale
}

func douglasFreshness(age time.Duration, tau float64) float64 {
	h := age.Hours()
	floor := 0.15
	if d := h / 24; d > 7 {
		floor = 0.15 - 0.10*math.Min(1, (d-7)/23)
	}
	return math.Max(floor, math.Exp(-h/tau))
}

// scoreDouglas calcula S (camada de não vistas) ou R (camada de vistas) de cada candidata.
func scoreDouglas(posts []Post, sg *douglasSignals, aff *Affinity, p douglasParams, seenMode bool) ([]douglasItem, []uint64) {
	now := time.Now()
	items := make([]douglasItem, 0, len(posts))
	var stale []uint64

	// Qualidade: velocidade de engajamento, em percentil dentro do pool.
	velocity := make([]float64, len(posts))
	for i := range posts {
		id := posts[i].ID
		age := now.Sub(posts[i].CreatedAt).Hours()
		velocity[i] = (sg.up[id] - sg.down[id] + 2*sg.comments[id] + 3*sg.reposts[id]) / math.Pow(math.Max(age, 0)+2, 0.8)
	}
	sorted := append([]float64(nil), velocity...)
	sort.Float64s(sorted)

	boost := func(w float64, strong bool) float64 {
		if sg.cold && strong {
			return w * 1.3
		}
		return w
	}
	aw := 1.0
	if sg.cold {
		aw = 0.5
	}
	if t := sg.tele.temperature; t >= 0 && t < 0.15 {
		aw *= 1.2 // o perfil está passando direto: aposta no que ele já gosta (7.1)
	}
	reputations := map[uint64]int64{}
	for i := range posts {
		reputations[posts[i].ProfileID] = posts[i].Profile.Reputation
	}
	repScore := douglasReputation(reputations)

	for i := range posts {
		post := posts[i]
		opn, isStale := douglasOpenLoops(&post, now)
		if isStale {
			stale = append(stale, post.ID)
			continue
		}
		it := douglasItem{post: post, author: post.ProfileID, format: douglasFormat(&post), opn: opn, seenLayer: seenMode}
		if post.CommunityID != nil {
			it.comm = *post.CommunityID
			it.origin = "community"
		} else {
			it.origin = "profile"
		}
		it.rel = sg.rel[post.ProfileID]

		// Afinidade com o autor e a comunidade: histórico (já com decaimento) + relação-base.
		var affA, affC float64
		if aff != nil {
			affA, affC = aff.Authors[post.ProfileID], aff.Communities[it.comm]
		}
		aut := math.Tanh((affA*10 + it.rel.base()) / 10)
		com := 0.0
		if it.comm != 0 {
			com = math.Tanh(affC * 10 / 10)
		}

		// Qualidade.
		rank := float64(sort.SearchFloat64s(sorted, velocity[i]))
		qua := 0.0
		if len(sorted) > 1 {
			qua = 2*rank/float64(len(sorted)-1) - 1
		}
		if up, down := sg.up[post.ID], sg.down[post.ID]; up+down >= 5 && down/(up+down) > 0.4 {
			qua = -1
		}
		fre := 2*douglasFreshness(now.Sub(post.CreatedAt), p.tau) - 1
		soc := 1 - math.Exp(-sg.soc[post.ID]/2)

		r := sg.recLikes[post.ProfileID] + 2*sg.recComments[post.ProfileID]
		if it.rel.followsMe {
			r += 2
		}
		if it.rel.bestFriendMe {
			r += 3
		}
		rec := math.Tanh(r / 4)
		it.rec = rec

		neg := math.Max(sg.negAuthor[post.ProfileID], sg.negCommunity[it.comm])
		exp := 0.0
		if neg <= 0.3 {
			d := 14.0
			if t, ok := sg.lastAuthor[post.ProfileID]; ok {
				d = math.Min(14, now.Sub(t).Hours()/24)
			}
			exp = math.Min(1, d/14)
		}
		fmtAdj := sg.tele.fmtAdj[it.format]
		hab := 0.0
		if sg.tele.hasHabit {
			if it.comm != 0 {
				hab = sg.tele.commShare
			} else if it.rel.follow && it.rel.followsMe {
				hab = math.Max(-0.5, sg.tele.friendShare-0.5*sg.tele.commShare)
			}
		}
		rep := repScore[post.ProfileID]
		if post.Profile.Verification != "" {
			rep += 0.1
		}
		fad := 0.35*math.Log(1+sg.n24Author[post.ProfileID]) + 0.2*math.Log(1+sg.n24Comm[it.comm])
		it.explore = exp >= 0.5 && neg <= 0.3 && qua >= 0

		if seenMode {
			novelty := 1 - math.Exp(-sg.newActivity[post.ID]/3)
			rest := 0.0
			if at, ok := sg.seenAt[post.ID]; ok {
				rest = 1 - math.Exp(-now.Sub(at).Hours()/72)
			}
			mark := 0.0
			if sg.myVote[post.ID] == string(db_enums.PostLikeTypeLike) {
				mark = 1
			}
			it.s = 0.35*novelty + 0.25*math.Max(0, math.Min(1, (aut+com)/2)) + 0.25*rest + 0.15*mark
			if sg.myVote[post.ID] == string(db_enums.PostLikeTypeDislike) {
				it.s *= 0.1
			}
			if at, ok := sg.seenAt[post.ID]; ok && now.Sub(at) < 6*time.Hour {
				it.s *= 0.3
			}
			it.terms = []douglasTerm{{"seen", 1}}
			items = append(items, it)
			continue
		}

		it.terms = []douglasTerm{
			{"Aut", 1.2 * p.wAut * aw * aut},
			{"Com", 0.8 * p.wCom * aw * com},
			{"Soc", 0.9 * boost(1, true) * soc},
			{"Qua", 0.7 * boost(1, true) * qua},
			{"Fre", 0.6 * boost(1, true) * fre},
			{"Fmt", 0.5 * fmtAdj},
			{"Rec", 0.5 * rec},
			{"Opn", 0.4 * opn},
			{"Hab", 0.4 * hab},
			{"Pre", 0.3 * sg.tele.presence[post.ID]},
			{"Rep", 0.15 * rep},
			{"Exp", 0.5 * boost(1, true) * exp},
			{"Neg", -1.4 * neg},
			{"Fad", -fad},
		}
		z := 0.0
		for _, t := range it.terms {
			z += t.value
		}
		it.s = 100 * sigmoid(z)
		items = append(items, it)
	}
	return items, stale
}

// douglasReason é a etiqueta do termo que mais pesou (seção 14).
func douglasReason(it *douglasItem) string {
	if it.seenLayer {
		return "Revisitando"
	}
	var best douglasTerm
	for _, t := range it.terms {
		if t.value > best.value {
			best = t
		}
	}
	switch best.name {
	case "Rec":
		return "Quem postou interagiu com você"
	case "Aut":
		if it.rel.bestFriend {
			return "Seu melhor amigo"
		}
		return "Você sempre interage com esta pessoa"
	case "Com":
		return "Da comunidade que você acompanha"
	case "Soc":
		return "Seus amigos curtiram"
	case "Opn":
		for i := range it.post.Fragments {
			switch it.post.Fragments[i].Type {
			case db_enums.PostFragmentPoll:
				return "Enquete encerrando"
			case db_enums.PostFragmentEvent:
				return "Evento esta semana"
			}
		}
	case "Exp":
		return "Faz tempo que você não vê esta pessoa"
	case "Qua":
		return "Está bombando agora"
	}
	return ""
}

// douglasQueuePenalty (8.1) e douglasBursts (8.3): quem posta muito não toma o feed.
func douglasQueuePenalty(items []douglasItem) {
	sort.SliceStable(items, func(a, b int) bool { return items[a].s > items[b].s })
	mult := []float64{1, 0.85, 0.70, 0.55, 0.40}
	count := map[uint64]int{}
	for i := range items {
		n := count[items[i].author]
		count[items[i].author]++
		if n >= len(mult) {
			n = len(mult) - 1
		}
		items[i].s *= mult[n]
	}
	sort.SliceStable(items, func(a, b int) bool { return items[a].s > items[b].s })
}

func douglasBursts(items []douglasItem) {
	byAuthor := map[uint64][]int{}
	for i := range items {
		byAuthor[items[i].author] = append(byAuthor[items[i].author], i)
	}
	for _, idx := range byAuthor {
		for _, i := range idx { // items já ordenados por s: o primeiro de cada janela é o líder
			window := 0
			for _, j := range idx {
				if d := items[i].post.CreatedAt.Sub(items[j].post.CreatedAt); d < 30*time.Minute && d > -30*time.Minute {
					window++
				}
			}
			if window < 3 {
				continue
			}
			for _, j := range idx {
				if j == i {
					continue
				}
				if d := items[i].post.CreatedAt.Sub(items[j].post.CreatedAt); d < 30*time.Minute && d > -30*time.Minute && j > i {
					items[j].deferred = true
				}
			}
		}
	}
}

func douglasSelect(items []douglasItem, limit int, p douglasParams, exploreQuota float64, general bool) []douglasItem {
	var chosen []douglasItem
	used := map[uint64]bool{}
	perAuthor, perComm := map[uint64]int{}, map[uint64]int{}
	allowed := func(it *douglasItem) bool {
		if used[it.post.ID] || perAuthor[it.author] >= p.perAuthor || (it.comm != 0 && perComm[it.comm] >= p.perCommunity) {
			return false
		}
		from := len(chosen) - 4
		if from < 0 {
			from = 0
		}
		sameFmt, sameOrigin := 0, 0
		for _, c := range chosen[from:] {
			if c.format == it.format {
				sameFmt++
			}
			if c.origin == it.origin {
				sameOrigin++
			}
		}
		return sameFmt < 3 && !(general && sameOrigin >= 3)
	}
	take := func(it *douglasItem) {
		used[it.post.ID] = true
		perAuthor[it.author]++
		if it.comm != 0 {
			perComm[it.comm]++
		}
		chosen = append(chosen, *it)
	}
	pass := func(deferred, exploreOnly bool, max int) {
		for i := range items {
			if len(chosen) >= limit || max <= 0 {
				return
			}
			it := &items[i]
			if it.deferred != deferred || (exploreOnly && !it.explore) || !allowed(it) {
				continue
			}
			take(it)
			if exploreOnly {
				items[i].explore = true
				max--
			}
		}
	}
	quota := int(math.Round(exploreQuota * float64(limit)))
	if quota > 0 {
		pass(false, true, quota)
	}
	for i := range chosen {
		chosen[i].explore = true
	}
	pass(false, false, limit)
	pass(true, false, limit)
	// As travas (autor, comunidade, formato, origem) são para não deixar uma pessoa tomar a tela, não para
	// encolher a página: havendo vaga e candidata, a candidata entra mesmo que a trava a recuse (seção 9.4).
	// Sem isso uma postagem recusada nunca volta, e a página sai curta com postagens já vistas no lugar.
	for i := range items {
		if len(chosen) >= limit {
			break
		}
		if !used[items[i].post.ID] {
			take(&items[i])
		}
	}
	return chosen
}

// douglasRhythm (10.2): a ordem final parece natural e prende. Seleção e ordem são coisas diferentes.
func douglasRhythm(chosen []douglasItem, absent bool) []douglasItem {
	n := len(chosen)
	if n <= 3 {
		return chosen
	}
	var hooks, expl []douglasItem
	for _, it := range chosen {
		if it.explore {
			expl = append(expl, it)
		} else {
			hooks = append(hooks, it)
		}
	}
	byS := func(a []douglasItem) {
		sort.SliceStable(a, func(i, j int) bool { return a[i].s > a[j].s })
	}
	byS(hooks)
	byS(expl)
	if absent { // modo de retorno (10.4): relações mais fortes primeiro
		strong := func(it douglasItem) bool { return it.rel.base() >= 3 || it.rec > 0.3 }
		sort.SliceStable(hooks, func(i, j int) bool { return strong(hooks[i]) && !strong(hooks[j]) })
	}
	slots := make([]*douglasItem, n)
	put := func(i int, it douglasItem) {
		if i < n && slots[i] == nil {
			slots[i] = &it
		}
	}
	pop := func(a *[]douglasItem) (douglasItem, bool) {
		if len(*a) == 0 {
			return douglasItem{}, false
		}
		it := (*a)[0]
		*a = (*a)[1:]
		return it, true
	}
	for i := 0; i < 3; i++ {
		if it, ok := pop(&hooks); ok {
			put(i, it)
		}
	}
	for _, i := range []int{3, 7} {
		if it, ok := pop(&expl); ok {
			put(i, it)
		}
	}
	// Fim da página: as candidatas mais fortes que sobraram.
	for i := n - 1; i >= n-2 && i >= 3; i-- {
		if slots[i] != nil {
			continue
		}
		if it, ok := pop(&hooks); ok {
			put(i, it)
		}
	}
	rest := append(hooks, expl...)
	byS(rest)
	opened := false
	for i := range slots {
		if slots[i] != nil {
			continue
		}
		pick := -1
		for j := range rest {
			if rest[j].opn > 0 && opened { // no máximo 1 laço aberto no meio
				continue
			}
			pick = j
			break
		}
		if pick < 0 && len(rest) > 0 {
			pick = 0
		}
		if pick < 0 {
			break
		}
		if rest[pick].opn > 0 {
			opened = true
		}
		slots[i] = &rest[pick]
		rest = append(rest[:pick:pick], rest[pick+1:]...)
	}
	out := make([]douglasItem, 0, n)
	for _, s := range slots {
		if s != nil {
			out = append(out, *s)
		}
	}
	// Nunca dois seguidos do mesmo autor: troca com a próxima que não repita.
	for i := 1; i < len(out); i++ {
		if out[i].author != out[i-1].author {
			continue
		}
		for j := i + 1; j < len(out); j++ {
			if out[j].author != out[i-1].author && (j+1 >= len(out) || out[j+1].author != out[i].author) {
				out[i], out[j] = out[j], out[i]
				break
			}
		}
	}
	return out
}

// douglasPick pontua o pool de uma camada e devolve até limit postagens, mais a informação de que não
// sobrou candidata visível (a camada se esgotou).
func douglasPick(viewer *Profile, p douglasParams, general bool, pool []Post, limit int, seenMode bool, served *FeedScroll, hydrate func([]Post) ([]Post, error), db *gorm.DB) ([]Post, bool, error) {
	// O pool já vem filtrado pelo SQL; a checagem completa de visibilidade roda só nas escolhidas, abaixo.
	if len(pool) == 0 {
		return nil, true, nil
	}
	visible := pool
	sg, err := loadDouglasSignals(viewer.ID, visible, seenMode, db)
	if err != nil {
		return nil, false, err
	}
	// Afinidade é reforço: se falhar, o feed segue sem ela.
	aff, err := GetAffinity(viewer.ID, db)
	if err != nil {
		aff = nil
	}
	items, stale := scoreDouglas(visible, sg, aff, p, seenMode)
	served.add(stale...)
	// Dedupe (5.12): vários reposts/citações do mesmo original, fica o de maior pontuação.
	sort.SliceStable(items, func(a, b int) bool { return items[a].s > items[b].s })
	seenOriginal := map[uint64]bool{}
	deduped := items[:0]
	for _, it := range items {
		if (it.post.Type == db_enums.PostTypeRepost || it.post.Type == db_enums.PostTypeQuote) && it.post.ParentID != nil {
			if seenOriginal[*it.post.ParentID] {
				served.add(it.post.ID)
				continue
			}
			seenOriginal[*it.post.ParentID] = true
		}
		deduped = append(deduped, it)
	}
	items = deduped
	if len(items) == 0 {
		return nil, len(pool) < douglasPoolSize, nil
	}
	if !seenMode {
		douglasQueuePenalty(items)
		douglasBursts(items)
	}

	quota := p.explore
	if sg.cold {
		quota = 0.35
	}
	switch t := sg.tele.temperature; {
	case t >= 0 && t < 0.15:
		quota = 0.10
	case t > 0.45:
		quota = 0.30
	}
	if seenMode || sg.tele.fatigued { // com a rolagem acelerada, só os melhores (7.3)
		quota = 0
	}
	chosen := douglasSelect(items, limit, p, quota, general)
	if len(chosen) == 0 { // as travas nunca podem deixar a página vazia havendo candidata
		chosen = items[:1]
	}
	chosen = douglasRhythm(chosen, sg.absent && served.empty() && !seenMode)

	out := make([]Post, len(chosen))
	for i := range chosen {
		out[i] = chosen[i].post
		out[i].Reason = douglasReason(&chosen[i])
	}
	// Só agora carrega os preloads completos e roda a visibilidade (contagens, original, thread), nas poucas escolhidas.
	if out, err = hydrate(out); err != nil {
		return nil, false, err
	}
	shown := FilterVisiblePosts(out, viewer, db)
	if len(shown) < len(out) {
		ok := make(map[uint64]bool, len(shown))
		for i := range shown {
			ok[shown[i].ID] = true
		}
		var hidden []Post
		for i := range out {
			if !ok[out[i].ID] {
				hidden = append(hidden, out[i])
			}
		}
		consume(served, hidden) // o que o perfil não pode ver sai do caminho, senão travaria o feed
	}
	consume(served, shown)
	if len(shown) == 0 {
		return nil, false, nil
	}
	return shown, len(items) == len(chosen) && len(pool) < douglasPoolSize, nil
}

// douglasFeed monta uma página: a camada de não vistas vem inteira antes da de vistas (seção 9). fetch
// devolve o pool (até size) já filtrado por SQL e sem o que a rolagem entregou.
func douglasFeed(viewer *Profile, p douglasParams, general bool, limit int, served *FeedScroll, fetch func(seen bool, size int) ([]Post, error), db *gorm.DB) ([]Post, error) {
	hydrate := func(posts []Post) ([]Post, error) { return hydrateFeedPosts(db, posts) }
	for attempt := 0; attempt < 20; attempt++ {
		pool, err := fetch(false, douglasPoolSize)
		if err != nil {
			return nil, err
		}
		posts, exhausted, err := douglasPick(viewer, p, general, pool, limit, false, served, hydrate, db)
		if err != nil {
			return nil, err
		}
		if len(posts) >= limit || (len(posts) > 0 && !exhausted) {
			return posts, nil
		}
		if len(pool) > 0 && len(posts) == 0 && !exhausted {
			continue // só havia o que o perfil não pode ver: segue para o próximo lote
		}
		// Acabou o novo: as vagas restantes vão para a camada de vistas, pelo reencontro.
		seenPool, err := fetch(true, douglasPoolSize)
		if err != nil {
			return nil, err
		}
		recycled, _, err := douglasPick(viewer, p, general, seenPool, limit-len(posts), true, served, hydrate, db)
		if err != nil {
			return nil, err
		}
		posts = append(posts, recycled...)
		if len(posts) > 0 || len(seenPool) == 0 {
			return posts, nil
		}
	}
	return []Post{}, nil
}
