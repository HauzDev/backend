package db_tables

import (
	"time"

	"gorm.io/gorm"
)

type ProfilePostHistory struct {
	ProfileID uint64    `gorm:"primaryKey;autoIncrement:false;not null" json:"profile_id"`
	Profile   Profile   `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	PostID    uint64    `gorm:"primaryKey;autoIncrement:false;not null" json:"post_id"`
	Post      Post      `gorm:"foreignKey:PostID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	At        time.Time `gorm:"not null;index:idx_profile_post_history_at" json:"at"`
}

func (base *ProfilePostHistory) BeforeCreate(tx *gorm.DB) error {
	base.At = time.Now()
	return nil
}

// FeedServed guarda o que uma rolagem de feed já entregou (ou descartou), por perfil e escopo (aba,
// comunidade ou canal). Substitui a lista que ficava no Redis: os feeds excluem essas postagens no
// próprio SQL. Linhas com mais de 6 h não contam e são apagadas na abertura da próxima rolagem.
type FeedServed struct {
	ProfileID uint64    `gorm:"primaryKey;autoIncrement:false;not null;index:idx_feed_served_at,priority:1" json:"-"`
	Profile   Profile   `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Scope     string    `gorm:"primaryKey;type:varchar(64);not null" json:"-"`
	PostID    uint64    `gorm:"primaryKey;autoIncrement:false;not null" json:"-"`
	At        time.Time `gorm:"not null;index:idx_feed_served_at,priority:2" json:"-"`
}

func (FeedServed) TableName() string { return "feed_served" }
