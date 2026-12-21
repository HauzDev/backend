package db_tables

import "time"

// CurrentTermsVersion é a versão dos Termos e da Política de Privacidade em vigor. Mudou? Todo mundo
// precisa aceitar de novo (a conta fica travada até lá, ver db_helpers.GetAuthedUserFromContext).
const CurrentTermsVersion = "2026-12-20"

type User struct {
	TableID
	Email         string      `gorm:"uniqueIndex:idx_user_email;not null;type:varchar" json:"email"`
	Password      string      `gorm:"not null;type:varchar" json:"-"` // Oculto no JSON por segurança
	ProfileID     *uint64     `gorm:"index:idx_user_profile" json:"profile_id,omitempty"`
	Profile       *Profile    `gorm:"foreignKey:ProfileID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"profile,omitempty"`
	Sessions      []Session   `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"sessions,omitempty"`
	Passkeys      []Passkey   `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"passkeys,omitempty"`
	OAuthAccounts []UserOAuth `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"oauth_accounts,omitempty"`
	CreatedAt     time.Time   `gorm:"not null;index:idx_user_created" json:"created_at"`
	UpdatedAt     time.Time   `gorm:"not null" json:"updated_at"`
	EmailVerified bool        `gorm:"default:false;not null" json:"email_verified"`
	Role          uint64      `gorm:"default:1;not null;index:idx_user_role" json:"role"` // db_enums.UserRole
	// Conta de um app (tabela apps): sem senha nem sessões, autentica só pelo token do app.
	IsApp bool `gorm:"default:false;not null;index:idx_user_is_app" json:"-"`

	// Versão dos termos que a pessoa aceitou (vazio: nunca aceitou, conta anterior ao aceite).
	TermsVersion    string     `gorm:"type:varchar;default:'';not null" json:"-"`
	TermsAcceptedAt *time.Time `json:"-"`

	// OTP (TOTP, RFC 6238). O segredo nunca é exposto no JSON.
	OTPSecret   *string `gorm:"type:varchar" json:"-"`
	OTPEnabled  bool    `gorm:"default:false;not null" json:"otp_enabled"`
	OTPLastStep int64   `gorm:"default:0;not null" json:"-"` // Último passo de tempo aceito, evita reutilizar o mesmo código
	// Seed dos códigos de recuperação do OTP (ver RecoveryCode). Só existe com o OTP ligado.
	RecoverySeed *string `gorm:"type:varchar" json:"-"`

	Invites    []Invite `gorm:"foreignKey:OwnedByID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"invites,omitempty"`
	UsedInvite *Invite  `gorm:"foreignKey:UsedByID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"used_invite,omitempty"`
}

// RecoveryCode é um código de recuperação do OTP. Guarda só sha256(seed + " " + código), com a seed
// em User.RecoverySeed. UsedAt preenchido: o código já foi gasto.
type RecoveryCode struct {
	UserID uint64     `gorm:"primaryKey;autoIncrement:false" json:"-"`
	User   User       `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Hash   string     `gorm:"primaryKey;size:64" json:"-"`
	UsedAt *time.Time `json:"-"`
}

// TrustedDomain é um domínio externo cujos links a conta abre sem perguntar.
type TrustedDomain struct {
	UserID    uint64    `gorm:"primaryKey;autoIncrement:false" json:"-"`
	User      User      `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Domain    string    `gorm:"primaryKey;size:253" json:"domain"`
	CreatedAt time.Time `gorm:"not null" json:"-"`
}

// UserSettings guarda as configurações gerais da conta (privacidade e notificações).
// É criado sob demanda com os valores padrão.
type UserSettings struct {
	UserID uint64 `gorm:"primaryKey;autoIncrement:false" json:"-"`
	User   User   `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`

	// Idioma da interface (pt, en, es, fr). Vazio: a pessoa não escolheu, vale o do aparelho.
	Language string `gorm:"size:5;default:'';not null" json:"language"`

	// Privacidade
	AllowOrganizationInvites bool `gorm:"default:true;not null" json:"allow_organization_invites"`
	SearchEngineIndexing     bool `gorm:"default:true;not null" json:"search_engine_indexing"`

	// Telemetria opcional (ver db_helpers.OptionalTelemetry). O que a plataforma já salva não tem flag.
	TelemetryPostOpens      bool `gorm:"default:true;not null" json:"telemetry_post_opens"`
	TelemetryCommentOpens   bool `gorm:"default:true;not null" json:"telemetry_comment_opens"`
	TelemetryProfileViews   bool `gorm:"default:true;not null" json:"telemetry_profile_views"`
	TelemetryCommunityViews bool `gorm:"default:true;not null" json:"telemetry_community_views"`
	TelemetryActivity       bool `gorm:"default:true;not null" json:"telemetry_activity"` // Ver db_tables.TelemetryEvent

	// Notificações: uma coluna por preferência (ver db_helpers.NotificationPreferences).
	NotifyFollows                bool `gorm:"default:true;not null" json:"follows"`
	NotifyFollowRequests         bool `gorm:"default:true;not null" json:"follow_requests"`
	NotifyFollowAccepted         bool `gorm:"default:true;not null" json:"follow_accepted"`
	NotifyBestFriends            bool `gorm:"default:true;not null" json:"best_friends"`
	NotifyComments               bool `gorm:"default:true;not null" json:"comments"`
	NotifyMentions               bool `gorm:"default:true;not null" json:"mentions"`
	NotifyLikes                  bool `gorm:"default:true;not null" json:"likes"`
	NotifyReposts                bool `gorm:"default:true;not null" json:"reposts"`
	NotifyQuotes                 bool `gorm:"default:true;not null" json:"quotes"`
	NotifyPollVotes              bool `gorm:"default:true;not null" json:"poll_votes"`
	NotifyAcknowledgments        bool `gorm:"default:true;not null" json:"acknowledgments"`
	NotifyAcknowledgmentApproved bool `gorm:"default:true;not null" json:"acknowledgment_approved"`
	NotifyAcknowledgmentComments bool `gorm:"default:true;not null" json:"acknowledgment_comments"`
	NotifyEventReminders         bool `gorm:"default:true;not null" json:"event_reminders"`
	NotifyEventStarted           bool `gorm:"default:true;not null" json:"event_started"`
	NotifyEventUpdates           bool `gorm:"default:true;not null" json:"event_updates"`
	NotifyEventAttendees         bool `gorm:"default:true;not null" json:"event_attendees"`
	NotifyInvites                bool `gorm:"default:true;not null" json:"invites"`
	NotifyOrganizationInvites    bool `gorm:"default:true;not null" json:"organization_invites"`
	NotifyOrganizationMembers    bool `gorm:"default:true;not null" json:"organization_members"`
	NotifyOrganizationMembership bool `gorm:"default:true;not null" json:"organization_membership"`
	NotifyCommunityMembers       bool `gorm:"default:true;not null" json:"community_members"`
	NotifyCommunityRequests      bool `gorm:"default:true;not null" json:"community_requests"`
	NotifyCommunityRoles         bool `gorm:"default:true;not null" json:"community_roles"`
	NotifyCommunityModeration    bool `gorm:"default:true;not null" json:"community_moderation"`
	NotifyPollEnded              bool `gorm:"default:true;not null" json:"poll_ended"`
	NotifyInviteUsed             bool `gorm:"default:true;not null" json:"invite_used"`
	// Também por e-mail o que é importante (desligado até a pessoa pedir).
	EmailImportant bool `gorm:"default:false;not null" json:"email_important"` // verdadeiro se algum dos avisos abaixo vai por e-mail

	// Quais avisos importantes também vão por e-mail (ver db_helpers.EmailPreferences); EmailImportant é o "algum".
	EmailModeration             bool `gorm:"default:false;not null" json:"email_moderation"`
	EmailCommunityModeration    bool `gorm:"default:false;not null" json:"email_community_moderation"`
	EmailOrganizationInvites    bool `gorm:"default:false;not null" json:"email_organization_invites"`
	EmailOrganizationMembership bool `gorm:"default:false;not null" json:"email_organization_membership"`
	EmailInvites                bool `gorm:"default:false;not null" json:"email_invites"`

	// Resumo do que a pessoa perdeu, a cada 2 semanas sem abrir o site (ver routes/shared.RunDigests).
	EmailDigest  bool       `gorm:"default:true;not null" json:"email_digest"`
	DigestSentAt *time.Time `json:"-"`
}
