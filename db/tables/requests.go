package db_tables

import (
	"time"

	. "hauz.dev/api/db/enums"
)

// OrganizationRequest é o pedido de criação de uma organização, aguardando um Admin.
type OrganizationRequest struct {
	TableID
	UserID     uint64        `gorm:"not null;index:idx_org_request_user" json:"-"`
	User       User          `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Username   string        `gorm:"not null;type:varchar" json:"username"`
	LcUsername string        `gorm:"not null;type:varchar;index:idx_org_request_username" json:"-"`
	Name       string        `gorm:"type:varchar" json:"name,omitempty"`
	Bio        string        `gorm:"type:text" json:"bio,omitempty"`
	Pronoun    string        `gorm:"type:varchar" json:"pronouns,omitempty"`
	Status     RequestStatus `gorm:"type:varchar;not null;index:idx_org_request_status" json:"status"`
	ReviewedBy *uint64       `json:"reviewed_by,omitempty"`
	Note       string        `gorm:"type:text" json:"note,omitempty"`
	CreatedAt  time.Time     `gorm:"not null;index:idx_org_request_created" json:"created_at"`
	ReviewedAt *time.Time    `json:"reviewed_at,omitempty"`

	Requester *Profile `gorm:"-" json:"requester,omitempty"`
}

// VerificationRequest é o pedido de selo de usuário verificado. Contém dados pessoais:
// só o próprio usuário e os Admins podem lê-lo.
type VerificationRequest struct {
	TableID
	UserID     uint64        `gorm:"not null;index:idx_verification_request_user" json:"-"`
	User       User          `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	ProfileID  uint64        `gorm:"not null" json:"-"`
	Username   string        `gorm:"not null;default:'';type:varchar" json:"username"` // Username no envio do pedido
	FullName   string        `gorm:"not null;type:varchar" json:"full_name"`
	Message    string        `gorm:"not null;type:text" json:"message"` // Por que quer o selo
	Proof      string        `gorm:"not null;type:text" json:"proof"`   // Como prova ser quem diz ser
	Links      StringArray   `gorm:"column:link_urls" json:"links"`
	Status     RequestStatus `gorm:"type:varchar;not null;index:idx_verification_request_status" json:"status"`
	ReviewedBy *uint64       `json:"reviewed_by,omitempty"`
	Note       string        `gorm:"type:text" json:"note,omitempty"`
	CreatedAt  time.Time     `gorm:"not null;index:idx_verification_request_created" json:"created_at"`
	ReviewedAt *time.Time    `json:"reviewed_at,omitempty"`

	Profile *Profile `gorm:"-" json:"profile,omitempty"`
}
