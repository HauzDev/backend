package db_helpers

import (
	"errors"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

func GetOrganizationMemberByUserAndOrganization(user *_db.User, organization *_db.Organization, data *gorm.DB) (*_db.OrganizationMember, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if user == nil || organization == nil {
		return nil, errors.New("User ou Organization é nulo")
	}

	// Só quem age vem com o cargo preenchido; alvos são montados apenas com o ID.
	staff := IsStaffAdmin(user)
	var member _db.OrganizationMember
	err := db.Where("user_id = ? AND organization_id = ?", user.ID, organization.ID).First(&member).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if !staff {
			return nil, nil
		}
		member = _db.OrganizationMember{OrganizationID: organization.ID, UserID: user.ID}
	}
	if staff {
		member.Status, member.Staff = "accepted", true
	}
	return &member, nil
}

func IsUserOrganizationMember(user *_db.User, organization *_db.Organization, data *gorm.DB) (bool, error) {
	db := getReadDB(data)
	if db == nil {
		return false, errors.New("DB não disponível")
	}
	if user == nil || organization == nil {
		return false, errors.New("User ou Organization é nulo")
	}

	member, err := GetOrganizationMemberByUserAndOrganization(user, organization, db)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return member != nil && member.Status == "accepted", nil
}

func GetOrganizationMemberRoles(member *_db.OrganizationMember, data *gorm.DB) ([]_db.OrganizationRole, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if member == nil {
		return nil, errors.New("Member é nulo")
	}
	if member.Staff {
		return []_db.OrganizationRole{{OrganizationID: member.OrganizationID, Name: "Administração da plataforma", Position: 0, Permissions: uint64(db_enums.OrganizationRolePermAdmin)}}, nil
	}

	var memberRoles []_db.OrganizationMemberRole
	err := db.Where("member_id = ? AND organization_id = ?", member.UserID, member.OrganizationID).Find(&memberRoles).Error
	if err != nil {
		return nil, err
	}

	roleIDs := make([]uint64, 0, len(memberRoles))
	for _, memberRole := range memberRoles {
		roleIDs = append(roleIDs, memberRole.OrganizationRoleID)
	}
	var roles []_db.OrganizationRole
	if len(roleIDs) > 0 {
		if err := db.Where("id IN ? AND organization_id = ?", roleIDs, member.OrganizationID).Find(&roles).Error; err != nil {
			return nil, err
		}
	}
	// Adiciona cargo de membro (posição 255), se ele for um membro da organização (faça a verificação se ele é membro)
	{
		var memberRole *_db.OrganizationRole
		err = db.Where("organization_id = ? AND position = ?", member.OrganizationID, db_enums.OrganizationRoleMember).First(&memberRole).Error
		if err != nil {
			return nil, err
		}

		if memberRole != nil {
			roles = append(roles, *memberRole)
		}
	}
	// Remove repetidos (caso o membro tenha o cargo de membro, por exemplo)
	uniqueRoles := make(map[uint64]bool)
	var finalRoles []_db.OrganizationRole
	for _, role := range roles {
		if !uniqueRoles[role.ID] {
			uniqueRoles[role.ID] = true
			finalRoles = append(finalRoles, role)
		}
	}
	return finalRoles, nil
}
func GetOrganizationUserRoles(user *_db.User, organization *_db.Organization, data *gorm.DB) ([]_db.OrganizationRole, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if user == nil || organization == nil {
		return nil, errors.New("User ou Organization é nulo")
	}

	member, err := GetOrganizationMemberByUserAndOrganization(user, organization, db)
	if err != nil {
		return nil, err
	}
	if member == nil || member.Status != "accepted" {
		return nil, errors.New("User não é membro da organização")
	}

	return GetOrganizationMemberRoles(member, db)
}
func GetUserOrganizationPermsByRoles(roles []_db.OrganizationRole) uint64 {
	var perms uint64 = 0
	for _, role := range roles {
		perms |= role.Permissions
	}
	return perms
}

func HasPermissionOrganization(perm_flags uint64, perm db_enums.OrganizationRolePerm) bool {
	return perm_flags&uint64(perm) != 0 || perm_flags&uint64(db_enums.OrganizationRolePermAdmin) != 0
}

func UserHaveOrganizationPerm(user *_db.User, organization *_db.Organization, perm db_enums.OrganizationRolePerm, data *gorm.DB) bool {
	db := getReadDB(data)
	if db == nil || user == nil || organization == nil || user.ID == 0 || organization.ID == 0 {
		return false
	}
	member, err := GetOrganizationMemberByUserAndOrganization(user, organization, db)
	if err != nil || member == nil || member.Status != "accepted" {
		return false
	}
	// Organização suspensa: os membros não fazem nada por ela.
	if !member.Staff {
		var current _db.Organization
		if err := db.Where("id = ?", organization.ID).Limit(1).Find(&current).Error; err != nil || current.IsSuspended() {
			return false
		}
	}
	roles, err := GetOrganizationMemberRoles(member, data)
	if err != nil {
		return false
	}
	perms := GetUserOrganizationPermsByRoles(roles)
	return HasPermissionOrganization(perms, perm)
}

func GetOrganizationByID(id uint64, data *gorm.DB) (*_db.Organization, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var org _db.Organization
	err := db.Where("id = ?", id).First(&org).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &org, nil
}

func GetProfileByOrganizationID(orgId uint64, data *gorm.DB) (*_db.Profile, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var org _db.Organization
	err := db.Where("id = ?", orgId).First(&org).Error
	if err != nil {
		return nil, err
	}
	if org.ProfileID == uint64(0) {
		return nil, errors.New("Perfil não encontrado para a organização")
	}
	var profile _db.Profile
	err = db.Where("id = ?", org.ProfileID).First(&profile).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

func GetOrganizationByUser(organizationID uint64, user *_db.User, data *gorm.DB) (*_db.Organization, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if user == nil || user.ID == 0 {
		return nil, errors.New("User é nulo ou inválido")
	}
	var org _db.Organization
	err := db.Where("id = ?", organizationID).First(&org).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	isMember, err := IsUserOrganizationMember(user, &org, data)
	if err != nil {
		return nil, err
	}
	if !isMember {
		return nil, nil
	}
	return &org, nil
}

func GetProfileByOrganization(organization *_db.Organization, data *gorm.DB) (*_db.Profile, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if organization == nil || organization.ID == 0 {
		return nil, errors.New("Organization é nulo ou inválido")
	}
	return GetProfileByID(organization.ProfileID, db)
}
