package db_enums

type PunishmentType string

const (
	PunishmentWarn    PunishmentType = "WARN"    // Só registra e avisa
	PunishmentSuspend PunishmentType = "SUSPEND" // Bloqueia a conta até expirar
	PunishmentBan     PunishmentType = "BAN"     // Bloqueia a conta permanentemente
)

type ReportTargetType string

const (
	ReportTargetPost    ReportTargetType = "POST"
	ReportTargetProfile ReportTargetType = "PROFILE"
)

type ReportStatus string

const (
	ReportStatusOpen      ReportStatus = "OPEN"
	ReportStatusResolved  ReportStatus = "RESOLVED"
	ReportStatusDismissed ReportStatus = "DISMISSED"
)

type ReportReason string

const (
	ReportReasonSpam          ReportReason = "SPAM"
	ReportReasonHarassment    ReportReason = "HARASSMENT"
	ReportReasonHate          ReportReason = "HATE"
	ReportReasonSexual        ReportReason = "SEXUAL"
	ReportReasonViolence      ReportReason = "VIOLENCE"
	ReportReasonIllegal       ReportReason = "ILLEGAL"
	ReportReasonImpersonation ReportReason = "IMPERSONATION"
	ReportReasonOther         ReportReason = "OTHER"
)

func (r ReportReason) Valid() bool {
	switch r {
	case ReportReasonSpam, ReportReasonHarassment, ReportReasonHate, ReportReasonSexual,
		ReportReasonViolence, ReportReasonIllegal, ReportReasonImpersonation, ReportReasonOther:
		return true
	}
	return false
}

// Origem da remoção de uma postagem (posts.removed_by). Vazio: apagada pelo autor.
const (
	PostRemovedByCommunity = "COMMUNITY"
	PostRemovedByPlatform  = "PLATFORM"
)

// Registro "conta excluída": herda o que não pode sumir quando uma conta é apagada.
const (
	DeletedUserID    uint64 = 1
	DeletedProfileID uint64 = 1
)

const NotificationModeration NotificationType = "MODERATION"
