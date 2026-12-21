package db_helpers

import (
	"time"

	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
)

// CommunityAudit registra uma ação de moderação. Use a mesma transação da ação.
func CommunityAudit(tx *gorm.DB, communityID, authorID, action uint64, details _db.AuditDetails) error {
	if err := nameTarget(tx, &details); err != nil {
		return err
	}
	return tx.Create(&_db.CommunityAuditLog{CommunityID: communityID, AuthorID: authorID, ActionFlag: action, AuditDetails: details, CreatedAt: time.Now()}).Error
}

// OrganizationAudit é o mesmo para organizações.
func OrganizationAudit(tx *gorm.DB, orgID, authorID, action uint64, details _db.AuditDetails) error {
	if err := nameTarget(tx, &details); err != nil {
		return err
	}
	return tx.Create(&_db.OrganizationAuditLog{OrganizationID: orgID, AuthorID: authorID, ActionFlag: action, AuditDetails: details, CreatedAt: time.Now().UTC()}).Error
}

// PlatformAudit registra uma ação da equipe da plataforma, ou o que não pode sumir junto com o alvo.
func PlatformAudit(tx *gorm.DB, authorID uint64, action string, details _db.AuditDetails) error {
	return tx.Create(&_db.PlatformAuditLog{AuthorID: authorID, Action: action, AuditDetails: details, CreatedAt: time.Now()}).Error
}

// nameTarget grava o username do alvo, para o registro continuar legível depois.
func nameTarget(tx *gorm.DB, d *_db.AuditDetails) error {
	if d.TargetUsername != "" {
		return nil
	}
	query := tx.Model(&_db.Profile{}).Select("profiles.username")
	switch {
	case d.TargetProfileID != nil:
		query = query.Where("profiles.id = ?", *d.TargetProfileID)
	case d.TargetUserID != nil:
		query = query.Joins("JOIN users ON users.profile_id = profiles.id").Where("users.id = ?", *d.TargetUserID)
	default:
		return nil
	}
	return query.Limit(1).Scan(&d.TargetUsername).Error
}
