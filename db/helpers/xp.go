package db_helpers

import (
	"errors"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// Pontos de XP. O XP é calculado a partir da atividade do perfil (não é armazenado),
// então muda automaticamente se algo for removido.
const (
	XPPerPost           = 10 // Postagem (POST, QUOTE, EVENT, GITHUB) que não é comentário
	XPPerComment        = 3  // Comentário
	XPPerUpvote         = 2  // UPVOTE recebido
	XPPerDownvote       = -1 // DOWNVOTE recebido
	XPPerFollower       = 5  // Seguidor aceito
	XPPerAcknowledgment = 25 // Reconhecimento aprovado recebido
	XPLevelBase         = 50 // Nível N precisa de 50 * N * (N + 1) de XP total
)

type ProfileXP struct {
	XP          int64            `json:"xp"`
	Level       int64            `json:"level"`
	LevelXP     int64            `json:"level_xp"`      // XP total onde o nível atual começa
	NextLevelXP int64            `json:"next_level_xp"` // XP total necessário para o próximo nível
	Breakdown   map[string]int64 `json:"breakdown"`
}

func XPForLevel(level int64) int64 {
	return XPLevelBase * level * (level + 1)
}

func GetProfileXP(profileID uint64, data *gorm.DB) (*ProfileXP, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var posts, comments, upvotes, downvotes, followers, acks int64
	notReposts := []db_enums.PostType{db_enums.PostTypePost, db_enums.PostTypeQuote, db_enums.PostTypeEvent, db_enums.PostTypeGithub}
	if err := db.Model(&_db.Post{}).Where("profile_id = ? AND deleted = false AND parent_id IS NULL AND type IN ?", profileID, notReposts).Count(&posts).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&_db.Post{}).Where("profile_id = ? AND deleted = false AND parent_id IS NOT NULL AND type = ?", profileID, db_enums.PostTypePost).Count(&comments).Error; err != nil {
		return nil, err
	}
	likes := db.Model(&_db.PostLike{}).Joins("JOIN posts ON posts.id = post_likes.post_id").Where("posts.profile_id = ? AND posts.deleted = false AND post_likes.profile_id <> ?", profileID, profileID)
	if err := likes.Session(&gorm.Session{}).Where("post_likes.type = ?", db_enums.PostLikeTypeLike).Count(&upvotes).Error; err != nil {
		return nil, err
	}
	if err := likes.Session(&gorm.Session{}).Where("post_likes.type = ?", db_enums.PostLikeTypeDislike).Count(&downvotes).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&_db.ProfileFollow{}).Where("following_id = ? AND status = ?", profileID, "accepted").Count(&followers).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&_db.Acknowledgment{}).Where("receiver_id = ? AND is_approved = true", profileID).Count(&acks).Error; err != nil {
		return nil, err
	}
	achievements, err := achievementsXP(profileID, db)
	if err != nil {
		return nil, err
	}
	breakdown := map[string]int64{
		"posts":           posts * XPPerPost,
		"comments":        comments * XPPerComment,
		"upvotes":         upvotes * XPPerUpvote,
		"downvotes":       downvotes * XPPerDownvote,
		"followers":       followers * XPPerFollower,
		"acknowledgments": acks * XPPerAcknowledgment,
		"achievements":    achievements,
	}
	var total int64
	for _, v := range breakdown {
		total += v
	}
	if total < 0 {
		total = 0
	}
	var level int64
	for XPForLevel(level+1) <= total {
		level++
	}
	return &ProfileXP{XP: total, Level: level, LevelXP: XPForLevel(level), NextLevelXP: XPForLevel(level + 1), Breakdown: breakdown}, nil
}
