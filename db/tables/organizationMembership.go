package db_tables

import "time"

// OrganizationOrgMember é uma organização (MemberOrganization) membro de outra (Organization). O vínculo
// não dá permissões: serve para a filiação. Status: pending (convite) ou accepted.
type OrganizationOrgMember struct {
	OrganizationID       uint64       `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Organization         Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	MemberOrganizationID uint64       `gorm:"primaryKey;autoIncrement:false;index:idx_org_org_member" json:"-"`
	MemberOrganization   Organization `gorm:"foreignKey:MemberOrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Status               string       `gorm:"not null;type:varchar;check:status IN ('pending','accepted')" json:"status"`
	CreatedAt            time.Time    `gorm:"not null" json:"created_at"`
}
