package db_helpers

import (
	"errors"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"

	. "hauz.dev/api/db/tables"
)

func GetPostPollVoteByProfilePollAndPost(profile *Profile, poll *PostFragment, post *Post, data *gorm.DB) (*PollVote, error) {
	if profile == nil || profile.ID == 0 || poll == nil || poll.ID == 0 || post == nil || post.ID == 0 || poll.PostID != post.ID {
		return nil, errors.New("Perfil ou Poll inválido")
	}
	var db = getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if poll.Type != db_enums.PostFragmentPoll {
		return nil, errors.New("Fragmento não é do tipo Poll")
	}

	var vote PollVote
	err := db.Where("profile_id = ? AND fragment_id = ?", profile.ID, poll.ID).First(&vote).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &vote, nil
}

func GetPostPollOptionByIdAndPoll(optionId uint64, poll *PostFragment, post *Post, data *gorm.DB) (*PollOption, error) {
	if optionId == 0 || poll == nil || poll.ID == 0 || post == nil || post.ID == 0 || poll.PostID != post.ID {
		return nil, nil
	}
	var db = getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if poll.Type != db_enums.PostFragmentPoll {
		return nil, errors.New("Fragmento não é do tipo Poll")
	}

	var option PollOption
	err := db.Where("id = ? AND fragment_id = ?", optionId, poll.ID).First(&option).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &option, nil
}

func CreatePostPollVote(profile *Profile, poll *PostFragment, post *Post, option *PollOption, data *gorm.DB) (*PollVote, error) {
	if profile == nil || profile.ID == 0 || poll == nil || poll.ID == 0 || post == nil || post.ID == 0 || option == nil || option.ID == 0 {
		return nil, errors.New("Perfil, Poll, Post ou Option inválido")
	}
	var db = getWriteDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if poll.Type != db_enums.PostFragmentPoll {
		return nil, errors.New("Fragmento não é do tipo Poll")
	}

	vote := &PollVote{
		FragmentID: poll.ID,
		ProfileID:  profile.ID,
		OptionID:   option.ID,
	}

	err := db.Create(vote).Error
	if err != nil {
		return nil, err
	}
	return vote, nil
}

// ApplyPollVisibility esconde a contagem de votos das enquetes que o perfil ainda não pode ver
// (não votou, a enquete não acabou e não é o autor) e preenche my_vote.
func ApplyPollVisibility(post *Post, viewerID uint64, data *gorm.DB) {
	if post == nil {
		return
	}
	db := getReadDB(data)
	if db == nil {
		return
	}
	now := time.Now()
	for i := range post.Fragments {
		f := &post.Fragments[i]
		if f.Type != db_enums.PostFragmentPoll {
			continue
		}
		var vote PollVote
		voted := false
		if viewerID != 0 && db.Where("fragment_id = ? AND profile_id = ?", f.ID, viewerID).Limit(1).Find(&vote).Error == nil && vote.FragmentID != 0 {
			voted = true
			opt := vote.OptionID
			f.MyVote = &opt
		}
		ended := f.EndsAt != nil && f.EndsAt.Before(now)
		if voted || ended || (viewerID != 0 && post.ProfileID == viewerID) {
			continue
		}
		for j := range f.Options {
			f.Options[j].Votes = nil
		}
	}
	if post.Parent != nil {
		ApplyPollVisibility(post.Parent, viewerID, db)
	}
}

// applyMyVote preenche Post.MyVote com o voto do perfil que está vendo.
func applyMyVote(post *Post, viewerID uint64, db *gorm.DB) error {
	if viewerID == 0 {
		return nil
	}
	var like PostLike
	if err := db.Where("post_id = ? AND profile_id = ?", post.ID, viewerID).Limit(1).Find(&like).Error; err != nil {
		return err
	}
	post.MyVote = like.Type
	return nil
}

func ApplyPollVisibilityAll(posts []Post, viewerID uint64, data *gorm.DB) {
	for i := range posts {
		ApplyPollVisibility(&posts[i], viewerID, data)
	}
}
