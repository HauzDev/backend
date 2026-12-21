package db_helpers

import (
	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
)

// AccessSet junta as listas que valem para um tipo de alvo (comunidade ou canal): cada lista "allow"
// precisa conter o alvo e nenhuma lista "block" pode conter. Sem listas, tudo é visível.
type AccessSet struct {
	allows []map[uint64]bool
	blocks map[uint64]bool
}

func (s *AccessSet) add(mode string, ids []uint64) {
	set := make(map[uint64]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	if mode == _db.OrgAccessModeBlock {
		if s.blocks == nil {
			s.blocks = map[uint64]bool{}
		}
		for id := range set {
			s.blocks[id] = true
		}
		return
	}
	s.allows = append(s.allows, set)
}

func (s *AccessSet) Restricted() bool { return s != nil && (len(s.allows) > 0 || len(s.blocks) > 0) }

func (s *AccessSet) Can(id uint64) bool {
	if s == nil {
		return true
	}
	if s.blocks[id] {
		return false
	}
	for _, allow := range s.allows {
		if !allow[id] {
			return false
		}
	}
	return true
}

// Materialize resume o conjunto numa única lista equivalente (mode "" = sem restrição).
func (s *AccessSet) Materialize() (string, []uint64) {
	if !s.Restricted() {
		return "", nil
	}
	if len(s.allows) == 0 {
		ids := make([]uint64, 0, len(s.blocks))
		for id := range s.blocks {
			ids = append(ids, id)
		}
		return _db.OrgAccessModeBlock, ids
	}
	ids := []uint64{}
	for id := range s.allows[0] {
		if s.Can(id) {
			ids = append(ids, id)
		}
	}
	return _db.OrgAccessModeAllow, ids
}

// OrgAccess é o que um membro pode alcançar agindo pela organização (soma do membro e de seus cargos).
type OrgAccess struct {
	Communities AccessSet
	Channels    AccessSet
}

func (a *OrgAccess) Restricted() bool {
	return a.Communities.Restricted() || a.Channels.Restricted()
}

// GetOrgAccess nunca devolve nil sem erro: sem restrições, tudo é visível.
func GetOrgAccess(orgID, userID uint64, data *gorm.DB) (*OrgAccess, error) {
	db := getReadDB(data)
	access := &OrgAccess{}

	var member _db.OrganizationMember
	if err := db.Where("organization_id = ? AND user_id = ?", orgID, userID).Limit(1).Find(&member).Error; err != nil {
		return nil, err
	}
	if member.CommunitiesRestricted { // lista antiga: só comunidades liberadas
		var ids []uint64
		if err := db.Model(&_db.OrganizationMemberCommunity{}).Where("organization_id = ? AND user_id = ?", orgID, userID).Pluck("community_id", &ids).Error; err != nil {
			return nil, err
		}
		access.Communities.add(_db.OrgAccessModeAllow, ids)
	}

	var roleIDs []uint64
	if err := db.Model(&_db.OrganizationMemberRole{}).Where("organization_id = ? AND member_id = ?", orgID, userID).Pluck("organization_role_id", &roleIDs).Error; err != nil {
		return nil, err
	}
	subjects := []struct {
		kind string
		id   uint64
	}{{_db.OrgAccessSubjectMember, userID}}
	for _, id := range roleIDs {
		subjects = append(subjects, struct {
			kind string
			id   uint64
		}{_db.OrgAccessSubjectRole, id})
	}
	for _, s := range subjects {
		var policies []_db.OrganizationAccessPolicy
		if err := db.Where("organization_id = ? AND subject_type = ? AND subject_id = ?", orgID, s.kind, s.id).Find(&policies).Error; err != nil {
			return nil, err
		}
		for _, p := range policies {
			var ids []uint64
			if err := db.Model(&_db.OrganizationAccessEntry{}).
				Where("organization_id = ? AND subject_type = ? AND subject_id = ? AND target_type = ?", orgID, s.kind, s.id, p.TargetType).
				Pluck("target_id", &ids).Error; err != nil {
				return nil, err
			}
			switch p.TargetType {
			case _db.OrgAccessTargetCommunity:
				access.Communities.add(p.Mode, ids)
			case _db.OrgAccessTargetChannel:
				access.Channels.add(p.Mode, ids)
			}
		}
	}
	return access, nil
}

// SetOrgAccessPolicy substitui a política (mode "" ou "all" remove) de um membro/cargo para um tipo de alvo.
func SetOrgAccessPolicy(orgID uint64, subjectType string, subjectID uint64, targetType, mode string, ids []uint64, tx *gorm.DB) error {
	where := tx.Where("organization_id = ? AND subject_type = ? AND subject_id = ? AND target_type = ?", orgID, subjectType, subjectID, targetType)
	if err := where.Delete(&_db.OrganizationAccessEntry{}).Error; err != nil {
		return err
	}
	if err := tx.Where("organization_id = ? AND subject_type = ? AND subject_id = ? AND target_type = ?", orgID, subjectType, subjectID, targetType).
		Delete(&_db.OrganizationAccessPolicy{}).Error; err != nil {
		return err
	}
	if mode != _db.OrgAccessModeAllow && mode != _db.OrgAccessModeBlock {
		return nil
	}
	if err := tx.Omit("Organization").Create(&_db.OrganizationAccessPolicy{OrganizationID: orgID, SubjectType: subjectType, SubjectID: subjectID, TargetType: targetType, Mode: mode}).Error; err != nil {
		return err
	}
	for _, id := range ids {
		row := _db.OrganizationAccessEntry{OrganizationID: orgID, SubjectType: subjectType, SubjectID: subjectID, TargetType: targetType, TargetID: id}
		if err := tx.Omit("Organization").Create(&row).Error; err != nil {
			return err
		}
	}
	return nil
}

// OrgAccessList devolve o modo e os alvos configurados diretamente para um membro/cargo.
func OrgAccessList(orgID uint64, subjectType string, subjectID uint64, targetType string, data *gorm.DB) (string, []uint64, error) {
	db := getReadDB(data)
	var p _db.OrganizationAccessPolicy
	if err := db.Where("organization_id = ? AND subject_type = ? AND subject_id = ? AND target_type = ?", orgID, subjectType, subjectID, targetType).Limit(1).Find(&p).Error; err != nil {
		return "", nil, err
	}
	if p.Mode == "" {
		return "all", []uint64{}, nil
	}
	ids := []uint64{}
	err := db.Model(&_db.OrganizationAccessEntry{}).
		Where("organization_id = ? AND subject_type = ? AND subject_id = ? AND target_type = ?", orgID, subjectType, subjectID, targetType).
		Order("target_id").Pluck("target_id", &ids).Error
	return p.Mode, ids, err
}
