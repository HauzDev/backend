package db_tables

import (
	"time"

	"gorm.io/gorm"
)

// InviteCodeTTL é o prazo de um código. O convite em si não expira: depois do prazo, o dono gera outro código.
const InviteCodeTTL = 7 * 24 * time.Hour

// Invite é um convite. Code fica vazio até o dono gerar um código.
type Invite struct {
	TableID
	OwnedByID     *uint64    `gorm:"index:idx_invite_creator" json:"owner_id,omitempty"`
	OwnedBy       *User      `gorm:"foreignKey:OwnedByID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"owner,omitempty"`
	Code          string     `gorm:"not null;index:idx_invite_code" json:"code"`
	CodeExpiresAt *time.Time `json:"code_expires_at,omitempty"`
	UsedByID      *uint64    `gorm:"uniqueIndex;index:idx_invite_user" json:"used_by_id,omitempty"`
	UsedBy        *User      `gorm:"foreignKey:UsedByID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"used_by,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	RevokedAt     *time.Time `json:"revoked_at,omitempty"` // revogado por um Admin, de vez
}

func (i *Invite) BeforeCreate(tx *gorm.DB) error {
	if i.Code != "" && i.CodeExpiresAt == nil {
		expires := time.Now().Add(InviteCodeTTL)
		i.CodeExpiresAt = &expires
	}
	return i.TableID.BeforeCreate(tx)
}
