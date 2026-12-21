package db_tables

import (
	"time"

	"gorm.io/gorm"
)

type PollOption struct {
	TableID
	FragmentID uint64       `gorm:"not null;index:idx_poll_option_fragment" json:"-"`
	Fragment   PostFragment `gorm:"foreignKey:FragmentID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Option     string       `gorm:"not null;type:varchar" json:"option"`
	Votes      *int64       `gorm:"-" json:"votes,omitempty"` // nil quando o resultado ainda está oculto para quem vê
	CreatedAt  time.Time    `gorm:"not null" json:"created_at"`
}

func (option *PollOption) AfterFind(tx *gorm.DB) error {

	var voteCount int64
	err := tx.Session(&gorm.Session{NewDB: true}).
		Model(&PollVote{}).
		Where("option_id = ?", option.ID).
		Count(&voteCount).Error
	if err != nil {
		return err
	}
	option.Votes = &voteCount
	return nil
}

type PollVote struct {
	FragmentID uint64       `gorm:"primaryKey;autoIncrement:false;not null" json:"fragment_id"`
	Fragment   PostFragment `gorm:"foreignKey:FragmentID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	ProfileID  uint64       `gorm:"primaryKey;autoIncrement:false;not null" json:"-"`
	Profile    Profile      `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	OptionID   uint64       `gorm:"not null;index:idx_poll_vote_option" json:"option_id"`
	Option     PollOption   `gorm:"foreignKey:OptionID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	CreatedAt  time.Time    `gorm:"not null" json:"created_at"`
}
