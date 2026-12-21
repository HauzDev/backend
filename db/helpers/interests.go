package db_helpers

import (
	"fmt"
	"log"
	"slices"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	_db "hauz.dev/api/db/tables"
)

const (
	InterestPostOpen      = "post_open"
	InterestCommentsOpen  = "comments_open"
	InterestProfileView   = "profile_view"
	InterestCommunityView = "community_view"
	InterestLike          = "like"
	InterestDislike       = "dislike"
	InterestComment       = "comment"
	InterestRepost        = "repost"
	InterestQuote         = "quote"
	InterestPollVote      = "poll_vote"
	InterestEventAttend   = "event_attend"
	InterestCommunityPost = "community_post"
	InterestFollow        = "follow"
	InterestCommunityJoin = "community_join"
	InterestBestFriend    = "best_friend"
	InterestAck           = "acknowledgment"
	InterestAckComment    = "acknowledgment_comment"
	InterestBlock         = "block"
	InterestPostReport    = "post_report"
	InterestProfileReport = "profile_report"
)

// interestWeights é o peso de cada sinal na pontuação.
var interestWeights = map[string]int{
	InterestPostOpen: 1, InterestCommentsOpen: 2, InterestProfileView: 1, InterestCommunityView: 1,
	InterestLike: 3, InterestDislike: -3, InterestComment: 5, InterestRepost: 4, InterestQuote: 5,
	InterestPollVote: 2, InterestEventAttend: 4, InterestCommunityPost: 5, InterestFollow: 5, InterestCommunityJoin: 5,
	InterestBestFriend: 5, InterestAck: 5, InterestAckComment: 3,
	InterestBlock: -10, InterestPostReport: -5, InterestProfileReport: -5,
}

const (
	InterestRetention    = 180 * 24 * time.Hour
	interestHalfLifeDays = 30
	interestViewWindow   = time.Hour
	interestTopLimit     = 20
)

// OptionalTelemetry liga cada flag de privacidade (coluna de user_settings e campo do JSON) aos sinais
// que ela controla. A regra: o que a plataforma já salva no banco por conta própria é registrado sempre;
// o que só a telemetria guardaria é opcional (ligado até a pessoa desligar).
var OptionalTelemetry = map[string][]string{
	"telemetry_post_opens":      {InterestPostOpen},
	"telemetry_comment_opens":   {InterestCommentsOpen},
	"telemetry_profile_views":   {InterestProfileView},
	"telemetry_community_views": {InterestCommunityView},
}

// interestAllowed informa se a conta dona do perfil deixa registrar o sinal (padrão: sim).
func interestAllowed(profileID uint64, kind string, db *gorm.DB) (bool, error) {
	for column, kinds := range OptionalTelemetry {
		if !slices.Contains(kinds, kind) {
			continue
		}
		var off int64
		err := db.Table("user_settings s").Joins("JOIN users u ON u.id = s.user_id").
			Where("u.profile_id = ? AND s."+column+" = false", profileID).Count(&off).Error
		return off == 0, err
	}
	return true, nil
}

func sameInterestTarget(q *gorm.DB, e _db.InterestEvent) *gorm.DB {
	q = q.Where("profile_id = ?", e.ProfileID)
	switch {
	case e.PostID != nil:
		return q.Where("post_id = ?", *e.PostID)
	case e.AuthorID != nil:
		return q.Where("post_id IS NULL AND author_id = ?", *e.AuthorID)
	case e.CommunityID != nil:
		return q.Where("post_id IS NULL AND community_id = ?", *e.CommunityID)
	}
	return q.Where("1 = 0")
}

func createInterest(e _db.InterestEvent, db *gorm.DB) error {
	if ok, err := interestAllowed(e.ProfileID, e.Kind, db); err != nil || !ok {
		return err
	}
	e.CreatedAt = time.Now()
	return db.Omit(clause.Associations).Create(&e).Error
}

// RecordInterestView registra uma visualização; repetições dentro de 1 hora são ignoradas.
func RecordInterestView(e _db.InterestEvent, data *gorm.DB) error {
	db := getWriteDB(data)
	var n int64
	err := sameInterestTarget(db.Model(&_db.InterestEvent{}), e).
		Where("kind = ? AND created_at > ?", e.Kind, time.Now().Add(-interestViewWindow)).Count(&n).Error
	if err != nil || n > 0 {
		return err
	}
	return createInterest(e, db)
}

// SetInterest mantém um único registro do alvo entre os tipos informados (ex.: curtida ou descurtida).
func SetInterest(e _db.InterestEvent, data *gorm.DB, replaces ...string) error {
	return getWriteDB(data).Transaction(func(tx *gorm.DB) error {
		if err := RemoveInterest(e, tx, append(replaces, e.Kind)...); err != nil {
			return err
		}
		return createInterest(e, tx)
	})
}

// AddInterest registra uma ação que pode se repetir (comentar, citar...).
func AddInterest(e _db.InterestEvent, data *gorm.DB) error {
	return createInterest(e, getWriteDB(data))
}

// RemoveInterest apaga os registros do alvo quando a pessoa desfaz a ação.
func RemoveInterest(e _db.InterestEvent, data *gorm.DB, kinds ...string) error {
	return sameInterestTarget(getWriteDB(data), e).Where("kind IN ?", kinds).Delete(&_db.InterestEvent{}).Error
}

// ForgetInterestAuthor apaga tudo o que o perfil registrou sobre outro (usado no bloqueio).
func ForgetInterestAuthor(profileID, authorID uint64, data *gorm.DB) error {
	return getWriteDB(data).Where("profile_id = ? AND author_id = ?", profileID, authorID).Delete(&_db.InterestEvent{}).Error
}

// ForgetInterestViews acompanha a limpeza do histórico (postID 0 = todas as postagens).
func ForgetInterestViews(profileID, postID uint64, data *gorm.DB) error {
	q := getWriteDB(data).Where("profile_id = ? AND post_id IS NOT NULL AND kind IN ?", profileID, []string{InterestPostOpen, InterestCommentsOpen})
	if postID != 0 {
		q = q.Where("post_id = ?", postID)
	}
	return q.Delete(&_db.InterestEvent{}).Error
}

func ClearInterests(profileID uint64, data *gorm.DB, kinds ...string) error {
	q := getWriteDB(data).Where("profile_id = ?", profileID)
	if len(kinds) > 0 {
		q = q.Where("kind IN ?", kinds)
	}
	return q.Delete(&_db.InterestEvent{}).Error
}

type InterestScore struct {
	Name  string  `json:"name"`
	Score float64 `json:"score"`
}

type InterestSummary struct {
	Authors     []InterestScore `json:"authors"`
	Communities []InterestScore `json:"communities"`
	PostTypes   []InterestScore `json:"post_types"`
}

// interestScoreSQL soma os pesos; um sinal perde metade do valor a cada 30 dias.
func interestScoreSQL() string {
	kinds := make([]string, 0, len(interestWeights))
	for k := range interestWeights {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	var cases strings.Builder
	for _, k := range kinds {
		fmt.Fprintf(&cases, " WHEN '%s' THEN %d", k, interestWeights[k])
	}
	return fmt.Sprintf("SUM((CASE e.kind%s ELSE 0 END) * POWER(0.5, EXTRACT(EPOCH FROM (now() - e.created_at))::float8 / %d))", cases.String(), interestHalfLifeDays*86400)
}

// GetInterestSummary devolve do que o perfil mais gosta.
func GetInterestSummary(profileID uint64, data *gorm.DB) (*InterestSummary, error) {
	db := getReadDB(data)
	score := interestScoreSQL()
	top := func(join, name string) ([]InterestScore, error) {
		out := []InterestScore{}
		err := db.Table("interest_events e").Joins(join).
			Select(name+" AS name, "+score+" AS score").
			Where("e.profile_id = ? AND e.created_at > ?", profileID, time.Now().Add(-InterestRetention)).
			Group(name).Having(score + " > 0").Order("score DESC, name").Limit(interestTopLimit).Scan(&out).Error
		return out, err
	}
	var s InterestSummary
	var err error
	if s.Authors, err = top("JOIN profiles t ON t.id = e.author_id", "t.username"); err != nil {
		return nil, err
	}
	if s.Communities, err = top("JOIN communities t ON t.id = e.community_id", "t.name"); err != nil {
		return nil, err
	}
	if s.PostTypes, err = top("JOIN posts t ON t.id = e.post_id", "t.type"); err != nil {
		return nil, err
	}
	return &s, nil
}

// PurgeOldInterests apaga os sinais e a navegação mais velhos que o prazo de retenção.
func PurgeOldInterests(data *gorm.DB) error {
	limit := time.Now().Add(-InterestRetention)
	if err := getWriteDB(data).Where("created_at <= ?", limit).Delete(&_db.TelemetryEvent{}).Error; err != nil {
		return err
	}
	return getWriteDB(data).Where("created_at <= ?", limit).Delete(&_db.InterestEvent{}).Error
}

// StartInterestPurgeJob roda PurgeOldInterests uma vez por dia.
func StartInterestPurgeJob() {
	go func() {
		for {
			if err := PurgeOldInterests(nil); err != nil {
				log.Println("telemetria: falha ao apagar sinais antigos:", err)
			}
			time.Sleep(24 * time.Hour)
		}
	}()
}
