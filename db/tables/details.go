package db_tables

import "time"

// AuditDetails são os dados de uma ação de auditoria. Cada ação preenche só o que faz sentido para ela.
// "old_*" é o valor anterior; o campo sem prefixo, o novo.
type AuditDetails struct {
	TargetUserID         *uint64 `json:"target_user_id,omitempty"`
	TargetProfileID      *uint64 `json:"target_profile_id,omitempty"`
	TargetUsername       string  `gorm:"type:varchar" json:"target_username,omitempty"`
	TargetOrganizationID *uint64 `json:"target_organization_id,omitempty"`
	TargetCommunityID    *uint64 `json:"target_community_id,omitempty"`

	PostID       *uint64 `json:"post_id,omitempty"`
	RoleID       *uint64 `json:"role_id,omitempty"`
	ChannelID    *uint64 `json:"channel_id,omitempty"`
	ReportID     *uint64 `json:"report_id,omitempty"`
	RequestID    *uint64 `json:"request_id,omitempty"`
	PunishmentID *uint64 `json:"punishment_id,omitempty"`
	InviteID     *uint64 `json:"invite_id,omitempty"`

	Reason          string `gorm:"type:text" json:"reason,omitempty"`
	DurationMinutes *int   `json:"duration_minutes,omitempty"`
	Status          string `gorm:"type:varchar" json:"status,omitempty"`
	PlatformRole    string `gorm:"type:varchar" json:"platform_role,omitempty"`
	Verification    string `gorm:"type:varchar" json:"verification,omitempty"`
	BetaFlag        string `gorm:"type:varchar" json:"beta_flag,omitempty"`
	Quantity        *int   `json:"quantity,omitempty"`
	UserCount       *int   `json:"user_count,omitempty"`

	Name            *string     `gorm:"type:varchar" json:"name,omitempty"`
	OldName         *string     `gorm:"type:varchar" json:"old_name,omitempty"`
	Bio             *string     `gorm:"type:text" json:"bio,omitempty"`
	Pronouns        *string     `gorm:"type:varchar" json:"pronouns,omitempty"`
	Position        *uint8      `json:"position,omitempty"`
	OldPosition     *uint8      `json:"old_position,omitempty"`
	Permissions     *uint64     `json:"permissions,omitempty"`
	OldPermissions  *uint64     `json:"old_permissions,omitempty"`
	Color           *uint32     `json:"color,omitempty"`
	OldColor        *uint32     `json:"old_color,omitempty"`
	ParentID        *uint64     `json:"parent_id,omitempty"`
	OldParentID     *uint64     `json:"old_parent_id,omitempty"`
	AllowedPerms    *uint64     `json:"allowed_perms,omitempty"`
	DeniedPerms     *uint64     `json:"denied_perms,omitempty"`
	RoleName        *string     `gorm:"type:varchar" json:"role_name,omitempty"`
	OldBio          *string     `gorm:"type:text" json:"old_bio,omitempty"`
	OldPronouns     *string     `gorm:"type:varchar" json:"old_pronouns,omitempty"`
	OldAllowedPerms *uint64     `json:"old_allowed_perms,omitempty"`
	OldDeniedPerms  *uint64     `json:"old_denied_perms,omitempty"`
	Restricted      *bool       `json:"restricted,omitempty"`
	Communities     StringArray `json:"communities,omitempty"`
	CommunitiesMode *string     `gorm:"type:varchar" json:"communities_mode,omitempty"`
	ChannelsMode    *string     `gorm:"type:varchar" json:"channels_mode,omitempty"`
	Channels        StringArray `json:"channels,omitempty"` // IDs dos canais
	Description     *string     `gorm:"type:text" json:"description,omitempty"`
	OldDescription  *string     `gorm:"type:text" json:"old_description,omitempty"`
	Visibility      *string     `gorm:"type:varchar" json:"visibility,omitempty"`
	OldVisibility   *string     `gorm:"type:varchar" json:"old_visibility,omitempty"`
}

// NotificationDetails são os dados extras de uma notificação; dependem do tipo.
type NotificationDetails struct {
	Action           string     `gorm:"type:varchar" json:"action,omitempty"` // MODERATION
	Reason           string     `gorm:"type:text" json:"reason,omitempty"`
	Note             string     `gorm:"type:text" json:"note,omitempty"`
	Status           string     `gorm:"type:varchar" json:"status,omitempty"`
	Username         string     `gorm:"type:varchar" json:"username,omitempty"`
	Verification     string     `gorm:"type:varchar" json:"verification,omitempty"`
	AcknowledgmentID *uint64    `json:"acknowledgment_id,omitempty"`
	EventID          *uint64    `json:"event_id,omitempty"`
	Title            string     `gorm:"type:varchar" json:"title,omitempty"`
	StartsAt         *time.Time `json:"starts_at,omitempty"`
	StartsAtChanged  *bool      `json:"starts_at_changed,omitempty"`
	Quantity         *int       `json:"quantity,omitempty"`                      // INVITE_RECEIVED
	OrganizationID   *uint64    `json:"organization_id,omitempty"`               // ORGANIZATION_*
	CommunityName    string     `gorm:"type:varchar" json:"community,omitempty"` // COMMUNITY_*
	Until            *time.Time `json:"until,omitempty"`                         // fim do silenciamento
	CommentID        *uint64    `json:"-"`                                       // ACKNOWLEDGMENT_COMMENT
}
