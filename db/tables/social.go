package db_tables

import (
	"time"
)

type Acknowledgment struct {
	TableID
	SenderID   uint64    `gorm:"not null;index:idx_ack_sender" json:"sender_id"`
	ReceiverID uint64    `gorm:"not null;index:idx_ack_receiver" json:"receiver_id"`
	Sender     *Profile  `gorm:"foreignKey:SenderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"sender,omitempty"`
	Receiver   *Profile  `gorm:"foreignKey:ReceiverID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"receiver,omitempty"`
	Message    string    `gorm:"type:text" json:"message,omitempty"`
	IsApproved bool      `gorm:"default:false;not null;index:idx_ack_approved" json:"is_approved"`
	CreatedAt  time.Time `gorm:"not null" json:"created_at"`

	Comments []AcknowledgmentComment `gorm:"foreignKey:AcknowledgmentID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"comments,omitempty"`
}

type AcknowledgmentComment struct {
	TableID
	AcknowledgmentID uint64          `gorm:"not null;index:idx_ack_comment_ack" json:"-"`
	Acknowledgment   *Acknowledgment `gorm:"foreignKey:AcknowledgmentID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	AuthorID         uint64          `gorm:"not null;index:idx_ack_comment_author" json:"-"`
	Author           *Profile        `gorm:"foreignKey:AuthorID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"author,omitempty"`
	Content          string          `gorm:"type:text;not null" json:"content"`
	CreatedAt        time.Time       `gorm:"not null" json:"created_at"`
}

type GithubIntegration struct {
	TableID
	CreatorID   uint64    `gorm:"not null;index:idx_gh_creator" json:"-"`
	Creator     *User     `gorm:"foreignKey:CreatorID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	ProfileID   uint64    `gorm:"not null;index:idx_gh_profile" json:"-"`
	Profile     *Profile  `gorm:"foreignKey:ProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Repository  string    `gorm:"not null;type:varchar" json:"repository"`
	SecretToken string    `gorm:"not null;type:varchar" json:"-"`
	CreatedAt   time.Time `gorm:"not null" json:"created_at"`
}
