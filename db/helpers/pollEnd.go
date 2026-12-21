package db_helpers

import (
	"log"
	"strings"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// pollEndGrace: se o job atrasar mais que isso, o aviso do resultado é descartado.
const pollEndGrace = 24 * time.Hour

// Resultados da enquete (NotificationDetails.Status do POLL_ENDED).
const (
	PollResultWinner  = "WINNER"
	PollResultTie     = "TIE"
	PollResultNoVotes = "NO_VOTES"
)

type pollOptionCount struct {
	Option string
	Votes  int
}

// PollOutcome diz o resultado: quem venceu (vários, se empatou), o total de votos e o tipo.
func PollOutcome(counts []pollOptionCount) (status string, winners []string, total int) {
	best := 0
	for _, c := range counts {
		total += c.Votes
		if c.Votes > best {
			best = c.Votes
		}
	}
	if best == 0 {
		return PollResultNoVotes, nil, 0
	}
	for _, c := range counts {
		if c.Votes == best {
			winners = append(winners, c.Option)
		}
	}
	if len(winners) > 1 {
		return PollResultTie, winners, total
	}
	return PollResultWinner, winners, total
}

// RunPollEndings avisa o autor e quem votou, com o resultado, quando uma enquete acaba.
func RunPollEndings(data *gorm.DB) error {
	db := getWriteDB(data)
	now := time.Now()
	var polls []struct {
		ID        uint64
		PostID    uint64
		Title     string
		ProfileID uint64
	}
	err := db.Table("post_fragments f").
		Select("f.id, f.post_id, f.title, p.profile_id").
		Joins("JOIN posts p ON p.id = f.post_id").
		Where("f.type = ? AND f.end_notified = false AND p.deleted = false AND f.ends_at IS NOT NULL AND f.ends_at <= ? AND f.ends_at > ?",
			db_enums.PostFragmentPoll, now, now.Add(-pollEndGrace)).
		Limit(200).Scan(&polls).Error
	if err != nil {
		return err
	}
	for _, poll := range polls {
		if err := db.Transaction(func(tx *gorm.DB) error { return notifyPollEnded(poll.ID, poll.PostID, poll.ProfileID, poll.Title, tx) }); err != nil {
			log.Println("enquete: falha ao avisar o resultado:", err)
		}
	}
	// Enquetes velhas demais ou apagadas não avisam; só saem da fila.
	return db.Model(&_db.PostFragment{}).
		Where("type = ? AND end_notified = false AND ends_at IS NOT NULL AND ends_at <= ?", db_enums.PostFragmentPoll, now.Add(-pollEndGrace)).
		Update("end_notified", true).Error
}

func notifyPollEnded(fragmentID, postID, authorID uint64, title string, tx *gorm.DB) error {
	var counts []pollOptionCount
	err := tx.Table("poll_options o").
		Select("o.option AS option, (SELECT COUNT(*) FROM poll_votes v WHERE v.option_id = o.id) AS votes").
		Where("o.fragment_id = ?", fragmentID).Order("o.id").Scan(&counts).Error
	if err != nil {
		return err
	}
	status, winners, total := PollOutcome(counts)
	var voters []uint64
	if err := tx.Model(&_db.PollVote{}).Where("fragment_id = ?", fragmentID).Pluck("profile_id", &voters).Error; err != nil {
		return err
	}
	recipients := append([]uint64{authorID}, voters...)
	seen := map[uint64]bool{}
	details := _db.NotificationDetails{Title: title, Status: status, Note: strings.Join(winners, "\n"), Quantity: &total}
	for _, id := range recipients {
		if seen[id] {
			continue
		}
		seen[id] = true
		pid := postID
		if err := Notify(id, db_enums.NotificationPollEnded, nil, &pid, details, tx); err != nil {
			log.Println("enquete: falha ao notificar:", err)
		}
	}
	return tx.Model(&_db.PostFragment{}).Where("id = ?", fragmentID).Update("end_notified", true).Error
}

// StartPollEndJob roda RunPollEndings a cada minuto.
func StartPollEndJob() {
	go func() {
		for {
			if err := RunPollEndings(nil); err != nil {
				log.Println("enquete: job de resultados falhou:", err)
			}
			time.Sleep(time.Minute)
		}
	}()
}
