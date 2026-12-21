package db_helpers

import (
	"strings"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// IsStaffAdmin: Admin ou Dono da plataforma.
func IsStaffAdmin(user *_db.User) bool {
	return user != nil && user.Role >= uint64(db_enums.UserRoleAdmin)
}

// CreateOrganization cria o perfil, a organização, os cargos padrão e põe ownerID como dono.
// Precisa rodar numa transação; o chamador confere antes se o username está livre.
func CreateOrganization(ownerID uint64, username, name, bio, pronouns string, tx *gorm.DB) (*_db.Organization, error) {
	if err := CheckOrganizationLimit(ownerID, tx); err != nil {
		return nil, err
	}
	profile := _db.Profile{Username: username, LcUsername: strings.ToLower(username), Bio: bio, Pronoun: pronouns, HideAchievements: true}
	if name != "" {
		profile.Name = &name
	}
	if err := tx.Create(&profile).Error; err != nil {
		return nil, err
	}
	org := _db.Organization{ProfileID: profile.ID}
	if err := tx.Create(&org).Error; err != nil {
		return nil, err
	}
	owner := _db.OrganizationRole{OrganizationID: org.ID, Name: "Owner", Position: 0, Permissions: uint64(db_enums.OrganizationRolePermAdmin)}
	if err := tx.Create(&owner).Error; err != nil {
		return nil, err
	}
	if err := tx.Create(&_db.OrganizationRole{OrganizationID: org.ID, Name: "Member", Position: db_enums.OrganizationRoleMember}).Error; err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if err := tx.Create(&_db.OrganizationMember{OrganizationID: org.ID, UserID: ownerID, Status: "accepted", CreatedAt: now}).Error; err != nil {
		return nil, err
	}
	if err := tx.Create(&_db.OrganizationMemberRole{OrganizationID: org.ID, MemberID: ownerID, OrganizationRoleID: owner.ID}).Error; err != nil {
		return nil, err
	}
	err := tx.Create(&_db.OrganizationAuditLog{OrganizationID: org.ID, AuthorID: ownerID, ActionFlag: db_enums.OrganizationAuditCreated, CreatedAt: now}).Error
	if err != nil {
		return nil, err
	}
	return &org, nil
}
