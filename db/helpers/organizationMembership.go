package db_helpers

import (
	"time"

	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
)

// OrgMembershipItem é uma linha das listas de organizações membro (ou das quais se é membro).
type OrgMembershipItem struct {
	OrganizationID uint64    `json:"organization_id"`
	Username       string    `json:"username"`
	Avatar         string    `json:"avatar,omitempty"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

// GetOrgMembership devolve o vínculo (convite ou membro); nil se não houver.
func GetOrgMembership(orgID, memberOrgID uint64, tx *gorm.DB) (*_db.OrganizationOrgMember, error) {
	var row _db.OrganizationOrgMember
	res := getWriteDB(tx).Where("organization_id = ? AND member_organization_id = ?", orgID, memberOrgID).Limit(1).Find(&row)
	if res.Error != nil || res.RowsAffected == 0 {
		return nil, res.Error
	}
	return &row, nil
}

// CreateOrgMembershipInvite cria o convite de uma organização para outra.
func CreateOrgMembershipInvite(orgID, memberOrgID uint64, tx *gorm.DB) error {
	row := _db.OrganizationOrgMember{OrganizationID: orgID, MemberOrganizationID: memberOrgID, Status: "pending", CreatedAt: time.Now()}
	return getWriteDB(tx).Omit("Organization", "MemberOrganization").Create(&row).Error
}

// AcceptOrgMembershipInvite aceita o convite pendente; retorna as linhas afetadas.
func AcceptOrgMembershipInvite(orgID, memberOrgID uint64, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Model(&_db.OrganizationOrgMember{}).
		Where("organization_id = ? AND member_organization_id = ? AND status = ?", orgID, memberOrgID, "pending").
		Update("status", "accepted")
	return res.RowsAffected, res.Error
}

// DeleteOrgMembership remove o vínculo e a filiação que dependia dele; retorna as linhas afetadas.
func DeleteOrgMembership(orgID, memberOrgID uint64, tx *gorm.DB) (int64, error) {
	db := getWriteDB(tx)
	if err := db.Model(&_db.Profile{}).
		Where("affiliated_organization_id = ? AND id IN (SELECT profile_id FROM organizations WHERE id = ?)", orgID, memberOrgID).
		Update("affiliated_organization_id", nil).Error; err != nil {
		return 0, err
	}
	res := db.Where("organization_id = ? AND member_organization_id = ?", orgID, memberOrgID).Delete(&_db.OrganizationOrgMember{})
	return res.RowsAffected, res.Error
}

func listOrgMemberships(filterColumn, otherColumn string, orgID uint64, page, limit int, tx *gorm.DB) ([]OrgMembershipItem, error) {
	out := []OrgMembershipItem{}
	err := getWriteDB(tx).Table("organization_org_members AS om").
		Select("o.id AS organization_id, p.username, p.avatar, om.status, om.created_at").
		Joins("JOIN organizations o ON o.id = om."+otherColumn).
		Joins("JOIN profiles p ON p.id = o.profile_id").
		Where("om."+filterColumn+" = ?", orgID).
		Order("om.created_at DESC, o.id DESC").Offset(page * limit).Limit(limit).Scan(&out).Error
	return out, err
}

// ListMemberOrganizations lista as organizações membro (e convidadas) da organização.
func ListMemberOrganizations(orgID uint64, page, limit int, tx *gorm.DB) ([]OrgMembershipItem, error) {
	return listOrgMemberships("organization_id", "member_organization_id", orgID, page, limit, tx)
}

// ListOrganizationMemberships lista as organizações das quais a organização é membro (ou convidada).
func ListOrganizationMemberships(memberOrgID uint64, page, limit int, tx *gorm.DB) ([]OrgMembershipItem, error) {
	return listOrgMemberships("member_organization_id", "organization_id", memberOrgID, page, limit, tx)
}
