package db_helpers

import (
	"errors"
	"log"
	"math"
	"time"
	_ "time/tzdata" // o fuso de Brasília não pode depender do sistema onde o servidor roda

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	. "hauz.dev/api/db/tables"
)

// ReputationHour: hora de Brasília em que as reputações são recalculadas todo dia.
const ReputationHour = 3

var brasilia = func() *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic(err)
	}
	return loc
}()

// GetProfileReputation devolve a reputação gravada no último cálculo diário.
func GetProfileReputation(profileID uint64, tx *gorm.DB) (int64, error) {
	db := getReadDB(tx)
	if db == nil {
		return 0, errors.New("DB não disponível")
	}
	var reputation int64
	err := db.Model(&Profile{}).Where("id = ?", profileID).Select("reputation").Scan(&reputation).Error
	return reputation, err
}

// computeReputation soma, entre as postagens e comentários do perfil (sem reposts e apagadas),
// ±log2(1 + |upvotes - downvotes|), com o sinal do saldo, e arredonda para inteiro. O logaritmo faz
// cada voto a mais na mesma postagem pesar menos, para cima e para baixo. E quanto mais a mesma pessoa
// repete o mesmo voto no perfil, menos ele vale: o primeiro pesa 1, o segundo 1/√2, o terceiro 1/√3...
//
// Não contam o voto do próprio autor (senão cada postagem já valeria um ponto), os votos de perfis de
// organização e os de quem está na cadeia de convites do autor apenas 1 nível: quem o convidou e quem
// ele convidou. Mais fundo que isso, em uma comunidade pequena quase todo mundo é ignorado e a
// reputação de todos fica em zero. Em perfil de organização, vale a
// cadeia de quem escreveu as postagens (org_user_id).
func computeReputation(profileID uint64, tx *gorm.DB) (int64, error) {
	var sum float64
	err := getReadDB(tx).Raw(`WITH autores AS (
			SELECT id FROM users WHERE profile_id = @profile
			UNION SELECT org_user_id FROM posts WHERE profile_id = @profile AND org_user_id IS NOT NULL
		), acima1 AS (
			SELECT owned_by_id AS id FROM invites WHERE used_by_id IN (SELECT id FROM autores)
		), abaixo1 AS (
			SELECT used_by_id AS id FROM invites WHERE owned_by_id IN (SELECT id FROM autores)
		), ignorados AS (
			SELECT profile_id FROM users
			WHERE profile_id IS NOT NULL AND id IN (
				SELECT id FROM autores UNION SELECT id FROM acima1 UNION SELECT id FROM abaixo1)
			UNION SELECT profile_id FROM organizations
		), votos AS (
			SELECT l.post_id,
				CASE l.type WHEN @up THEN 1.0 ELSE -1.0 END
				/ SQRT(ROW_NUMBER() OVER (PARTITION BY l.profile_id, l.type ORDER BY l.created_at, l.post_id)) AS peso
			FROM posts p
			JOIN post_likes l ON l.post_id = p.id AND l.profile_id <> p.profile_id
				AND l.profile_id NOT IN (SELECT profile_id FROM ignorados)
			WHERE p.profile_id = @profile AND p.deleted = false AND p.type IN @types AND l.type IN (@up, @down)
		)
		SELECT COALESCE(SUM(SIGN(net) * LN(1 + ABS(net)) / LN(2)), 0)
		FROM (SELECT SUM(peso) AS net FROM votos GROUP BY post_id) AS saldos`,
		map[string]any{
			"profile": profileID, "up": db_enums.PostLikeTypeLike, "down": db_enums.PostLikeTypeDislike,
			"types": []db_enums.PostType{db_enums.PostTypePost, db_enums.PostTypeQuote, db_enums.PostTypeEvent, db_enums.PostTypeGithub},
		},
	).Scan(&sum).Error
	return int64(math.Round(sum)), err
}

// RecalculateReputations recalcula os perfis ainda não calculados desde since e devolve quantos foram.
// Entram os que têm postagens e os que têm reputação a zerar.
func RecalculateReputations(since time.Time, tx *gorm.DB) (int, error) {
	db := getWriteDB(tx)
	if db == nil {
		return 0, errors.New("DB não disponível")
	}
	var ids []uint64
	err := db.Model(&Profile{}).
		Where("id <> ? AND (reputation_at IS NULL OR reputation_at < ?)", db_enums.DeletedProfileID, since).
		Where("(reputation <> 0 OR EXISTS (SELECT 1 FROM posts WHERE posts.profile_id = profiles.id))").
		Pluck("id", &ids).Error
	if err != nil {
		return 0, err
	}
	for i, id := range ids {
		reputation, err := computeReputation(id, db)
		if err != nil {
			return i, err
		}
		// Exec: os campos são somente leitura no modelo, para um Save do perfil não os sobrescrever.
		err = db.Exec("UPDATE profiles SET reputation = ?, reputation_at = ? WHERE id = ?", reputation, time.Now(), id).Error
		if err != nil {
			return i, err
		}
	}
	return len(ids), nil
}

// RecalculateAllReputations recalcula todas agora e remonta a lista de destaques.
func RecalculateAllReputations(tx *gorm.DB) (int, error) {
	return RecalculateReputations(time.Now(), tx)
}

// NextReputationRun devolve o próximo ReputationHour de Brasília depois de now.
func NextReputationRun(now time.Time) time.Time {
	local := now.In(brasilia)
	next := time.Date(local.Year(), local.Month(), local.Day(), ReputationHour, 0, 0, 0, brasilia)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

// StartReputationJob recalcula todo dia às ReputationHour. Ao subir, recupera o cálculo perdido
// enquanto o servidor estava fora (ou o primeiro de todos).
func StartReputationJob() {
	go func() {
		for {
			since := NextReputationRun(time.Now()).AddDate(0, 0, -1)
			_, err := RecalculateReputations(since, nil)
			if err != nil {
				log.Println("reputação:", err)
			}
			time.Sleep(time.Until(NextReputationRun(time.Now())))
		}
	}()
}
