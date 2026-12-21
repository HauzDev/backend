package db_tables

import "time"

// Tipos de FeedMute.
const (
	FeedMuteCommunity = "COMMUNITY" // "Não recomendar essa comunidade"
	FeedMuteChannel   = "CHANNEL"   // "Não recomendar esse canal"
	FeedMuteProfile   = "PROFILE"   // "Não recomendar postagens desse usuário"
	FeedMutePost      = "POST"      // "Não tenho interesse" (guardado; hoje só tira a postagem do feed)
)

// FeedMute é o que o perfil pediu para não ver no feed. Sem chave estrangeira para o alvo:
// se ele for apagado, a linha apenas deixa de valer.
type FeedMute struct {
	ProfileID uint64    `gorm:"primaryKey;autoIncrement:false;not null" json:"-"`
	Profile   Profile   `gorm:"foreignKey:ProfileID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Kind      string    `gorm:"primaryKey;type:varchar(12);not null" json:"kind"`
	TargetID  uint64    `gorm:"primaryKey;autoIncrement:false;not null" json:"-"`
	CreatedAt time.Time `gorm:"not null" json:"created_at"`
}
