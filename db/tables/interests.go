package db_tables

import "time"

// InterestEvent é um sinal do que o perfil gosta (abriu, curtiu, seguiu, entrou...).
// De propósito não guarda IP, aparelho, localização, texto digitado nem a opção votada em enquetes.
type InterestEvent struct {
	HiddenTableID
	ProfileID uint64  `gorm:"not null;index:idx_interest_profile_kind,priority:1"`
	Profile   Profile `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Kind      string  `gorm:"type:varchar;not null;index:idx_interest_profile_kind,priority:2"`

	// Alvo: a postagem (com o autor e a comunidade dela), um perfil (AuthorID) ou uma comunidade.
	PostID      *uint64    `gorm:"index:idx_interest_post"`
	Post        *Post      `gorm:"foreignKey:PostID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	AuthorID    *uint64    `gorm:"index:idx_interest_author"`
	Author      *Profile   `gorm:"foreignKey:AuthorID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	CommunityID *uint64    `gorm:"index:idx_interest_community"`
	Community   *Community `gorm:"foreignKey:CommunityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`

	CreatedAt time.Time `gorm:"not null;index:idx_interest_created"`
}
