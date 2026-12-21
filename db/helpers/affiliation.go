package db_helpers

import (
	"reflect"

	"gorm.io/gorm"

	. "hauz.dev/api/db"
	_db "hauz.dev/api/db/tables"
)

// notSuspendedOrgSQL filtra organizações suspensas (alias o).
const notSuspendedOrgSQL = "(o.suspended_at IS NULL OR (o.suspended_until IS NOT NULL AND o.suspended_until <= now()))"

// memberProfileSQL diz se o perfil é membro aceito da organização: pela conta dona do perfil, ou por
// ser o perfil de uma organização membro dela.
func memberProfileSQL(profileID, orgID string) string {
	return "(EXISTS (SELECT 1 FROM users u JOIN organization_members m ON m.user_id = u.id WHERE u.profile_id = " + profileID +
		" AND m.organization_id = " + orgID + " AND m.status = 'accepted')" +
		" OR EXISTS (SELECT 1 FROM organizations c JOIN organization_org_members om ON om.member_organization_id = c.id WHERE c.profile_id = " + profileID +
		" AND om.organization_id = " + orgID + " AND om.status = 'accepted'))"
}

// A filiação aparece em todo lugar onde o perfil aparece, então é preenchida em toda leitura de Profile
// (inclusive por Preload), em lote.
func init() {
	OnOpen(func(db *gorm.DB) error {
		return db.Callback().Query().After("gorm:after_query").Register("hauz:profile_affiliation", fillAffiliations)
	})
}

var profileType = reflect.TypeOf(_db.Profile{})

func fillAffiliations(db *gorm.DB) {
	if db.Error != nil || db.Statement.Schema == nil || db.Statement.Schema.ModelType != profileType {
		return
	}
	var profiles []*_db.Profile
	var collect func(v reflect.Value)
	collect = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer:
			if !v.IsNil() {
				collect(v.Elem())
			}
		case reflect.Slice:
			for i := range v.Len() {
				collect(v.Index(i))
			}
		case reflect.Struct:
			if v.Type() == profileType && v.CanAddr() {
				p := v.Addr().Interface().(*_db.Profile)
				if p.AffiliatedOrganizationID != nil {
					profiles = append(profiles, p)
				}
			}
		}
	}
	collect(db.Statement.ReflectValue)
	if len(profiles) == 0 {
		return
	}
	ids := make([]uint64, len(profiles))
	for i, p := range profiles {
		ids[i] = p.ID
	}
	affiliations, err := GetProfileAffiliations(ids, db.Session(&gorm.Session{NewDB: true}))
	if err != nil {
		_ = db.AddError(err)
		return
	}
	for _, p := range profiles {
		p.AffiliatedBy = affiliations[p.ID]
	}
}

// GetProfileAffiliations devolve o username da organização de cada perfil com filiação válida (os
// demais ficam fora do mapa).
func GetProfileAffiliations(profileIDs []uint64, tx *gorm.DB) (map[uint64]*string, error) {
	out := map[uint64]*string{}
	if len(profileIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		ProfileID uint64
		Username  string
	}
	err := getWriteDB(tx).Table("profiles AS p").
		Select("p.id AS profile_id, op.username").
		Joins("JOIN organizations o ON o.id = p.affiliated_organization_id").
		Joins("JOIN profiles op ON op.id = o.profile_id").
		Where("p.id IN ?", profileIDs).Where(notSuspendedOrgSQL).Where(memberProfileSQL("p.id", "o.id")).Scan(&rows).Error
	for _, r := range rows {
		out[r.ProfileID] = &r.Username
	}
	return out, err
}

// SetProfileAffiliation grava a filiação do perfil (nil desfilia).
func SetProfileAffiliation(profileID uint64, orgID *uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.Profile{}).Where("id = ?", profileID).Update("affiliated_organization_id", orgID).Error
}

// clearMemberAffiliation desfaz a filiação de quem está saindo da organização.
func clearMemberAffiliation(orgID, userID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.Profile{}).
		Where("affiliated_organization_id = ? AND id IN (SELECT profile_id FROM users WHERE id = ?)", orgID, userID).
		Update("affiliated_organization_id", nil).Error
}

// ListAffiliationOptions lista as organizações às quais o perfil (de conta ou de organização) pode se
// filiar: aquelas das quais é membro aceito e que não estão suspensas.
func ListAffiliationOptions(profileID uint64, page, limit int, tx *gorm.DB) ([]_db.Organization, error) {
	var out []_db.Organization
	err := getWriteDB(tx).Preload("Profile").
		Where("id IN (SELECT o.id FROM organizations o WHERE "+notSuspendedOrgSQL+" AND "+memberProfileSQL("?", "o.id")+")", profileID, profileID).
		Order("created_at ASC, id ASC").Offset(page * limit).Limit(limit).Find(&out).Error
	return out, err
}

// IsProfileMemberOfOrganization informa se o perfil é membro aceito da organização.
func IsProfileMemberOfOrganization(profileID, orgID uint64, tx *gorm.DB) (bool, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.Organization{}).Where("id = ?", orgID).
		Where(memberProfileSQL("?", "organizations.id"), profileID, profileID).Count(&n).Error
	return n > 0, err
}

// CountAffiliatedProfiles conta os filiados da organização dona do perfil. É 0 quando o perfil não é de
// organização, quando ela está suspensa ou quando ninguém se filiou.
func CountAffiliatedProfiles(profileID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getWriteDB(tx).Table("profiles AS p").
		Joins("JOIN organizations o ON o.id = p.affiliated_organization_id").
		Where("o.profile_id = ?", profileID).Where(notSuspendedOrgSQL).Where(memberProfileSQL("p.id", "o.id")).Count(&n).Error
	return n, err
}

// ListAffiliatedProfiles lista os perfis filiados à organização, omitindo os com bloqueio (em qualquer
// sentido) com o visitante.
func ListAffiliatedProfiles(orgID, viewerID uint64, page, limit int, tx *gorm.DB) ([]_db.Profile, error) {
	out := make([]_db.Profile, 0)
	err := getWriteDB(tx).
		Where("affiliated_organization_id = ?", orgID).
		Where(memberProfileSQL("profiles.id", "profiles.affiliated_organization_id")).
		Where("NOT EXISTS (SELECT 1 FROM profile_blocks b WHERE (b.blocker_id = ? AND b.blocked_id = profiles.id) OR (b.blocker_id = profiles.id AND b.blocked_id = ?))", viewerID, viewerID).
		Order("lc_username ASC").Offset(page * limit).Limit(limit).Find(&out).Error
	return out, err
}
