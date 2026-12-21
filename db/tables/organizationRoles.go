package db_tables

type OrganizationRole struct {
	TableID
	OrganizationID uint64       `gorm:"not null;index:idx_org_role_org;uniqueIndex:idx_org_role_position" json:"-"`
	Organization   Organization `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"organization"`
	Name           string       `gorm:"not null;type:varchar" json:"name"`
	Position       uint8        `gorm:"not null;uniqueIndex:idx_org_role_position" json:"position"`
	Permissions    uint64       `gorm:"not null;default:0" json:"permissions"`
	Color          *uint32      `json:"color"`
}

type OrganizationMemberRole struct {
	OrganizationID     uint64             `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Organization       Organization       `gorm:"foreignKey:OrganizationID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"organization"`
	MemberID           uint64             `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Member             OrganizationMember `gorm:"foreignKey:OrganizationID,MemberID;references:OrganizationID,UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	OrganizationRoleID uint64             `gorm:"primaryKey;autoIncrement:false" json:"organization_role_id"`
	OrganizationRole   OrganizationRole   `gorm:"foreignKey:OrganizationRoleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"organization_role"`
}
