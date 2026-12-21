package db_helpers

import (
	"database/sql"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// BannedSQL é a expressão "a conta tem suspensão/banimento ativo" (users deve estar na query).
const BannedSQL = "EXISTS (SELECT 1 FROM user_punishments p WHERE p.user_id = users.id AND p.type IN ('SUSPEND','BAN') AND p.revoked_at IS NULL AND (p.expires_at IS NULL OR p.expires_at > now()))"

const activePunishmentSQL = "revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now())"

// UserRow é uma conta como o Admin a vê nas listas.
type UserRow struct {
	ID            uint64
	Username      string
	Email         string
	EmailVerified bool
	OTPEnabled    bool
	Role          uint64
	CreatedAt     time.Time
	Banned        bool
}

func userRowQuery(tx *gorm.DB) *gorm.DB {
	return getWriteDB(tx).Table("users").
		Select("users.id, profiles.username, users.email, users.email_verified, users.otp_enabled, users.role, users.created_at, " + BannedSQL + " AS banned").
		Joins("LEFT JOIN profiles ON profiles.id = users.profile_id")
}

// EscapeLike escapa os curingas do LIKE.
func EscapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// UserRowFilter filtra a lista de contas do Admin.
type UserRowFilter struct {
	Search string // username ou email
	Role   *uint64
	Banned bool
}

// ListUserRows lista contas para o Admin.
func ListUserRows(f UserRowFilter, page, limit int, tx *gorm.DB) ([]UserRow, error) {
	q := userRowQuery(tx)
	if s := strings.TrimSpace(f.Search); s != "" {
		like := "%" + EscapeLike(strings.ToLower(s)) + "%"
		q = q.Where("profiles.lc_username LIKE ? OR lower(users.email) LIKE ?", like, like)
	}
	if f.Role != nil {
		q = q.Where("users.role = ?", *f.Role)
	}
	if f.Banned {
		q = q.Where(BannedSQL)
	}
	var rows []UserRow
	err := q.Order("users.id DESC").Offset(page * limit).Limit(limit).Scan(&rows).Error
	return rows, err
}

// ListStaffRows lista contas com cargo acima de membro.
func ListStaffRows(tx *gorm.DB) ([]UserRow, error) {
	var rows []UserRow
	err := userRowQuery(tx).Where("users.role > ?", uint64(db_enums.UserRoleMember)).Order("users.role DESC, users.id").Scan(&rows).Error
	return rows, err
}

// GetUserRowByUsername devolve a conta do username; nil se não existir.
func GetUserRowByUsername(username string, tx *gorm.DB) (*UserRow, error) {
	var row UserRow
	res := userRowQuery(tx).Where("profiles.lc_username = ?", strings.ToLower(strings.TrimSpace(username))).Limit(1).Scan(&row)
	if res.Error != nil || res.RowsAffected == 0 {
		return nil, res.Error
	}
	return &row, nil
}

// UserModerationStats são os números de uma conta para o Admin.
type UserModerationStats struct {
	ActiveSessions int64
	LastSeenAt     *time.Time
	Punishments    int64
	Warnings       int64
	Posts          int64
	ReportsAgainst int64
}

// GetUserModerationStats reúne os números de uma conta.
func GetUserModerationStats(userID uint64, tx *gorm.DB) (UserModerationStats, error) {
	db := getWriteDB(tx)
	var s UserModerationStats
	for _, err := range []error{
		db.Model(&_db.Session{}).Where("user_id = ? AND expires_at > now()", userID).Count(&s.ActiveSessions).Error,
		db.Model(&_db.Session{}).Where("user_id = ?", userID).Select("max(last_used)").Scan(&s.LastSeenAt).Error,
		db.Model(&_db.UserPunishment{}).Where("user_id = ?", userID).Count(&s.Punishments).Error,
		db.Model(&_db.UserPunishment{}).Where("user_id = ? AND type = 'WARN'", userID).Count(&s.Warnings).Error,
		db.Model(&_db.Post{}).Where("deleted_at IS NULL AND profile_id = (SELECT profile_id FROM users WHERE id = ?)", userID).Count(&s.Posts).Error,
		db.Model(&_db.Report{}).Where("profile_id = (SELECT profile_id FROM users WHERE id = ?)", userID).Count(&s.ReportsAgainst).Error,
	} {
		if err != nil {
			return s, err
		}
	}
	return s, nil
}

// ListPunishmentRows lista as punições da plataforma (cada linha vira um map, como a rota devolve).
func ListPunishmentRows(onlyActive bool, punishmentType string, page, limit int, tx *gorm.DB) ([]map[string]any, error) {
	q := getWriteDB(tx).Table("user_punishments p").
		Select("p.id, p.type, p.level, p.reason, p.expires_at, p.revoked_at, p.created_at, target.username AS username, author.username AS punished_by").
		Joins("JOIN users tu ON tu.id = p.user_id LEFT JOIN profiles target ON target.id = tu.profile_id").
		Joins("JOIN users au ON au.id = p.punished_by LEFT JOIN profiles author ON author.id = au.profile_id")
	if onlyActive {
		q = q.Where("p.revoked_at IS NULL AND (p.expires_at IS NULL OR p.expires_at > now())")
	}
	switch t := strings.ToUpper(punishmentType); t {
	case "WARN", "SUSPEND", "BAN":
		q = q.Where("p.type = ?", t)
	}
	out := []map[string]any{}
	err := q.Order("p.id DESC").Offset(page * limit).Limit(limit).Scan(&out).Error
	return out, err
}

// ListProfilePunishments lista as punições da conta do perfil.
func ListProfilePunishments(profileID uint64, page, limit int, tx *gorm.DB) ([]_db.UserPunishment, error) {
	var out []_db.UserPunishment
	err := getWriteDB(tx).Where("user_id IN (SELECT id FROM users WHERE profile_id = ?)", profileID).Order("id DESC").Offset(page * limit).Limit(limit).Find(&out).Error
	return out, err
}

// GetPunishmentByID devolve a punição; ID == 0 se não existir.
func GetPunishmentByID(id uint64, tx *gorm.DB) (*_db.UserPunishment, error) {
	var p _db.UserPunishment
	err := getWriteDB(tx).Where("id = ?", id).Limit(1).Find(&p).Error
	return &p, err
}

// RevokePunishment marca a punição como revogada.
func RevokePunishment(id, byUserID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.UserPunishment{}).Where("id = ?", id).Updates(map[string]interface{}{"revoked_at": time.Now(), "revoked_by": byUserID}).Error
}

// PlatformStats conta os números gerais da plataforma.
func PlatformStats(tx *gorm.DB) (map[string]int64, error) {
	db := getWriteDB(tx)
	day := time.Now().Add(-24 * time.Hour)
	week := time.Now().Add(-7 * 24 * time.Hour)
	out := map[string]int64{}
	for _, item := range []struct {
		key string
		q   *gorm.DB
	}{
		{"users", db.Model(&_db.User{})},
		{"users_last_24h", db.Model(&_db.User{}).Where("created_at > ?", day)},
		{"users_last_7d", db.Model(&_db.User{}).Where("created_at > ?", week)},
		{"staff", db.Model(&_db.User{}).Where("role > ?", uint64(db_enums.UserRoleMember))},
		{"active_sessions", db.Model(&_db.Session{}).Where("expires_at > now()")},
		{"posts", db.Model(&_db.Post{}).Where("deleted_at IS NULL")},
		{"posts_last_24h", db.Model(&_db.Post{}).Where("deleted_at IS NULL AND created_at > ?", day)},
		{"posts_removed", db.Model(&_db.Post{}).Where("deleted_at IS NOT NULL AND removed_by = 'PLATFORM'")},
		{"communities", db.Model(&_db.Community{})},
		{"organizations", db.Model(&_db.Organization{})},
		{"open_reports", db.Model(&_db.Report{}).Where("status = ?", db_enums.ReportStatusOpen)},
		{"active_punishments", db.Model(&_db.UserPunishment{}).Where(activePunishmentSQL + " AND type <> 'WARN'")},
		{"pending_organization_requests", db.Model(&_db.OrganizationRequest{}).Where("status = ?", db_enums.RequestStatusPending)},
		{"pending_verification_requests", db.Model(&_db.VerificationRequest{}).Where("status = ?", db_enums.RequestStatusPending)},
	} {
		var n int64
		if err := item.q.Count(&n).Error; err != nil {
			return nil, err
		}
		out[item.key] = n
	}
	return out, nil
}

// ListActiveUserIDsForInvites lista as contas convidadas e ativas na última semana, sem suspensão/banimento.
func ListActiveUserIDsForInvites(tx *gorm.DB) ([]uint64, error) {
	var ids []uint64
	since := time.Now().AddDate(0, 0, -7)
	err := getWriteDB(tx).Model(&_db.User{}).
		Where("id <> ?", db_enums.DeletedUserID).
		Where("id IN (SELECT used_by_id FROM invites WHERE used_by_id IS NOT NULL)").
		Where(`(id IN (SELECT user_id FROM sessions WHERE last_used >= @since OR created_at >= @since)
			OR profile_id IN (SELECT profile_id FROM telemetry_events WHERE created_at >= @since)
			OR profile_id IN (SELECT profile_id FROM posts WHERE created_at >= @since))`, sql.Named("since", since)).
		Where("id NOT IN (SELECT user_id FROM user_punishments WHERE type IN ? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now()))",
			[]db_enums.PunishmentType{db_enums.PunishmentSuspend, db_enums.PunishmentBan}).
		Pluck("id", &ids).Error
	return ids, err
}

// GetPostForModeration devolve a postagem (mesmo apagada); ID == 0 se não existir.
func GetPostForModeration(id uint64, tx *gorm.DB) (*_db.Post, error) {
	var post _db.Post
	err := getWriteDB(tx).Where("id = ?", id).Limit(1).Find(&post).Error
	return &post, err
}

// UpdatePostFields aplica as alterações na postagem.
func UpdatePostFields(post *_db.Post, updates map[string]interface{}, tx *gorm.DB) error {
	return getWriteDB(tx).Model(post).Updates(updates).Error
}

// GetReportsByID devolve a denúncia (lista vazia se não existir).
func GetReportsByID(id uint64, tx *gorm.DB) ([]_db.Report, error) {
	var reports []_db.Report
	err := getWriteDB(tx).Where("id = ?", id).Limit(1).Find(&reports).Error
	return reports, err
}

// ListReportsByStatus lista as denúncias da plataforma por status.
func ListReportsByStatus(status db_enums.ReportStatus, page, limit int, tx *gorm.DB) ([]_db.Report, error) {
	var reports []_db.Report
	q := getWriteDB(tx).Where("status = ?", status).Order("created_at ASC, id ASC")
	// CLOSED é o histórico: tudo que já foi decidido, do mais recente para o mais antigo.
	if status == "CLOSED" {
		q = getWriteDB(tx).Where("status <> ?", db_enums.ReportStatusOpen).Order("handled_at DESC, id DESC")
	}
	err := q.Offset(page * limit).Limit(limit).Find(&reports).Error
	return reports, err
}

// HandleReport fecha a denúncia aberta; retorna as linhas afetadas.
func HandleReport(id, userID uint64, status db_enums.ReportStatus, note string, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Model(&_db.Report{}).Where("id = ? AND status = ?", id, db_enums.ReportStatusOpen).
		Updates(map[string]interface{}{"status": status, "note": note, "handled_by_id": userID, "handled_at": time.Now()})
	return res.RowsAffected, res.Error
}

// ListPlatformAuditLogs lista a auditoria da plataforma, com filtros opcionais.
func ListPlatformAuditLogs(action, authorID string, page, limit int, tx *gorm.DB) ([]_db.PlatformAuditLog, error) {
	q := getWriteDB(tx)
	if action != "" {
		q = q.Where("action = ?", action)
	}
	if authorID != "" {
		q = q.Where("author_id = ?", authorID)
	}
	var logs []_db.PlatformAuditLog
	err := q.Order("created_at DESC, id DESC").Offset(page * limit).Limit(limit).Find(&logs).Error
	return logs, err
}

// ListCommunitiesByName lista as comunidades por nome.
func ListCommunitiesByName(page, limit int, tx *gorm.DB) ([]_db.Community, error) {
	var out []_db.Community
	err := getWriteDB(tx).Order("lc_name").Offset(page * limit).Limit(limit).Find(&out).Error
	return out, err
}

// ListOrganizationsWithProfile lista as organizações com o perfil carregado.
func ListOrganizationsWithProfile(page, limit int, tx *gorm.DB) ([]_db.Organization, error) {
	var out []_db.Organization
	err := getWriteDB(tx).Preload("Profile").Order("id").Offset(page * limit).Limit(limit).Find(&out).Error
	return out, err
}

// ListOrganizationRequestsByStatus lista os pedidos de organização.
func ListOrganizationRequestsByStatus(status db_enums.RequestStatus, page, limit int, tx *gorm.DB) ([]_db.OrganizationRequest, error) {
	var out []_db.OrganizationRequest
	err := getWriteDB(tx).Where("status = ?", status).Order("created_at ASC, id ASC").Offset(page * limit).Limit(limit).Find(&out).Error
	return out, err
}

// ListVerificationRequestsByStatus lista os pedidos de verificação.
func ListVerificationRequestsByStatus(status db_enums.RequestStatus, page, limit int, tx *gorm.DB) ([]_db.VerificationRequest, error) {
	var out []_db.VerificationRequest
	err := getWriteDB(tx).Where("status = ?", status).Order("created_at ASC, id ASC").Offset(page * limit).Limit(limit).Find(&out).Error
	return out, err
}

// DeleteUserSessions apaga todas as sessões da conta.
func DeleteUserSessions(userID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Where("user_id = ?", userID).Delete(&_db.Session{}).Error
}

// ResetUserOTP desliga o OTP da conta.
// Também apaga os códigos de recuperação.
func ResetUserOTP(userID uint64, tx *gorm.DB) error {
	if err := getWriteDB(tx).Model(&_db.User{}).Where("id = ?", userID).Updates(map[string]any{"otp_enabled": false, "otp_secret": nil, "otp_last_step": 0, "recovery_seed": nil}).Error; err != nil {
		return err
	}
	return getWriteDB(tx).Where("user_id = ?", userID).Delete(&_db.RecoveryCode{}).Error
}

// SetUserRole troca o cargo de plataforma da conta.
func SetUserRole(userID, role uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.User{}).Where("id = ?", userID).Update("role", role).Error
}

// SetProfileVerification troca o selo do perfil.
func SetProfileVerification(profileID uint64, v db_enums.VerificationType, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.Profile{}).Where("id = ?", profileID).Update("verification", v).Error
}

// GetProfileForUpdate trava e devolve o perfil.
func GetProfileForUpdate(id uint64, tx *gorm.DB) (*_db.Profile, error) {
	var p _db.Profile
	err := getWriteDB(tx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&p).Error
	return &p, err
}

// LockByID trava a linha pelo ID e a carrega em dest; false se não existir.
func LockByID(dest any, id uint64, tx *gorm.DB) (bool, error) {
	res := getWriteDB(tx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Limit(1).Find(dest)
	return res.RowsAffected > 0, res.Error
}

// ReviewRequest grava a decisão de um pedido (OrganizationRequest/VerificationRequest).
func ReviewRequest(model any, id uint64, status db_enums.RequestStatus, note string, reviewerID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Model(model).Where("id = ?", id).
		Updates(map[string]interface{}{"status": status, "note": note, "reviewed_by": reviewerID, "reviewed_at": time.Now()}).Error
}

// UpdateByID aplica alterações numa linha de qualquer tabela de model.
func UpdateByID(model any, id any, updates map[string]any, tx *gorm.DB) error {
	return getWriteDB(tx).Model(model).Where("id = ?", id).Updates(updates).Error
}

// RevokeOwnInvite revoga o convite do dono ainda não usado; retorna as linhas afetadas.
func RevokeOwnInvite(id, ownerID uint64, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Model(&_db.Invite{}).Where("id = ? AND owned_by_id = ? AND used_by_id IS NULL AND revoked_at IS NULL", id, ownerID).
		Updates(map[string]any{"revoked_at": time.Now(), "code": "", "code_expires_at": nil})
	return res.RowsAffected, res.Error
}

// CountOwnInvite conta (0 ou 1) o convite do dono.
func CountOwnInvite(id, ownerID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.Invite{}).Where("id = ? AND owned_by_id = ?", id, ownerID).Count(&n).Error
	return n, err
}

// GetProfileByUserID devolve o perfil da conta; ID == 0 se a conta ou o perfil não existir.
func GetProfileByUserID(userID uint64, tx *gorm.DB) (*_db.Profile, error) {
	var p _db.Profile
	err := getWriteDB(tx).Where("id = (?)", getWriteDB(tx).Model(&_db.User{}).Select("profile_id").Where("id = ?", userID)).Limit(1).Find(&p).Error
	return &p, err
}
