package db_tables

// Política de visibilidade de um membro ou cargo da organização, por tipo de alvo.
// Sem linha = tudo visível. Mode "allow" = só os alvos listados; "block" = todos menos os listados.
const (
	OrgAccessSubjectMember   = "member"
	OrgAccessSubjectRole     = "role"
	OrgAccessTargetCommunity = "community"
	OrgAccessTargetChannel   = "channel"
	OrgAccessModeAllow       = "allow"
	OrgAccessModeBlock       = "block"
)

type OrganizationAccessPolicy struct {
	OrganizationID uint64       `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Organization   Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	SubjectType    string       `gorm:"primaryKey;type:varchar" json:"-"`
	SubjectID      uint64       `gorm:"primaryKey;autoIncrement:false" json:"-"`
	TargetType     string       `gorm:"primaryKey;type:varchar" json:"-"`
	Mode           string       `gorm:"not null;type:varchar" json:"mode"`
}

type OrganizationAccessEntry struct {
	OrganizationID uint64       `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Organization   Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	SubjectType    string       `gorm:"primaryKey;type:varchar;index:idx_org_access_subject,priority:2" json:"-"`
	SubjectID      uint64       `gorm:"primaryKey;autoIncrement:false;index:idx_org_access_subject,priority:3" json:"-"`
	TargetType     string       `gorm:"primaryKey;type:varchar" json:"-"`
	TargetID       uint64       `gorm:"primaryKey;autoIncrement:false" json:"-"`
}
