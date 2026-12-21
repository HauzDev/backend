package db_helpers

import (
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// ---- convites ----

// SetInviteCode grava o código e a validade do convite.
func SetInviteCode(invite *_db.Invite, code string, expires time.Time, tx *gorm.DB) error {
	return getWriteDB(tx).Model(invite).Updates(map[string]any{"code": code, "code_expires_at": expires}).Error
}

// ClearInviteCode limpa o código do convite.
func ClearInviteCode(invite *_db.Invite, tx *gorm.DB) error {
	return getWriteDB(tx).Model(invite).Updates(map[string]any{"code": "", "code_expires_at": nil}).Error
}

// LockOwnInvite trava e devolve o convite do dono; ID == 0 se não existir.
func LockOwnInvite(id, ownerID uint64, tx *gorm.DB) (*_db.Invite, error) {
	var invite _db.Invite
	err := getWriteDB(tx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND owned_by_id = ?", id, ownerID).Limit(1).Find(&invite).Error
	return &invite, err
}

// ---- configurações / conta ----

// UpdateUserSettings aplica alterações nas configurações do usuário.
func UpdateUserSettings(userID uint64, updates map[string]interface{}, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.UserSettings{}).Where("user_id = ?", userID).Updates(updates).Error
}

// UpdateUserFields aplica alterações na conta.
func UpdateUserFields(userID uint64, updates map[string]interface{}, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.User{}).Where("id = ?", userID).Updates(updates).Error
}

// SetUserOTPLastStep grava o passo do OTP usado; false se o passo já tinha sido usado.
func SetUserOTPLastStep(userID uint64, step int64, tx *gorm.DB) (bool, error) {
	res := getWriteDB(tx).Model(&_db.User{}).Where("id = ? AND otp_last_step < ?", userID, step).Update("otp_last_step", step)
	return res.RowsAffected > 0, res.Error
}

// SetUserPasswordAndDropOtherSessions troca a senha e apaga as outras sessões.
func SetUserPasswordAndDropOtherSessions(userID uint64, hash string, keepSessionID uint64, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if err := db.Model(&_db.User{}).Where("id = ?", userID).Update("password", hash).Error; err != nil {
		return err
	}
	return db.Where("user_id = ? AND id <> ?", userID, keepSessionID).Delete(&_db.Session{}).Error
}

// ResetUserPassword troca a senha, confirma o e-mail e apaga todas as sessões e logins sociais
// vinculados: a recuperação precisa tirar quem tenha entrado na conta.
func ResetUserPassword(userID uint64, hash string, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if err := db.Model(&_db.User{}).Where("id = ?", userID).Updates(map[string]any{"password": hash, "email_verified": true}).Error; err != nil {
		return err
	}
	if err := db.Where("user_id = ?", userID).Delete(&_db.UserOAuth{}).Error; err != nil {
		return err
	}
	return db.Where("user_id = ?", userID).Delete(&_db.Session{}).Error
}

// GetUserRow devolve a conta pelo ID (erro se não existir).
func GetUserRow(id uint64, tx *gorm.DB) (*_db.User, error) {
	var user _db.User
	err := getWriteDB(tx).First(&user, "id = ?", id).Error
	return &user, err
}

// SaveUser grava a conta inteira.
func SaveUser(user *_db.User, tx *gorm.DB) error {
	return getWriteDB(tx).Save(user).Error
}

// ---- sessões ----

// ListActiveSessions lista as sessões ativas da conta.
func ListActiveSessions(userID uint64, page, limit int, tx *gorm.DB) ([]_db.Session, error) {
	var out []_db.Session
	err := getWriteDB(tx).Where("user_id = ? AND expires_at > now()", userID).Order("created_at DESC, id DESC").Offset(page * limit).Limit(limit).Find(&out).Error
	return out, err
}

// DeleteOtherSessions apaga as sessões da conta, menos a atual.
func DeleteOtherSessions(userID, keepSessionID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Where("user_id = ? AND id <> ?", userID, keepSessionID).Delete(&_db.Session{}).Error
}

// DeleteUserSession apaga uma sessão da conta; retorna as linhas afetadas.
func DeleteUserSession(sessionID, userID uint64, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Where("id = ? AND user_id = ?", sessionID, userID).Delete(&_db.Session{})
	return res.RowsAffected, res.Error
}

// ---- passkeys ----

// ListUserPasskeys lista as passkeys da conta.
func ListUserPasskeys(userID uint64, tx *gorm.DB) ([]_db.Passkey, error) {
	var out []_db.Passkey
	err := getWriteDB(tx).Where("user_id = ?", userID).Order("created_at ASC").Find(&out).Error
	return out, err
}

// ListPasskeySessions lista as sessões ativas abertas com passkey.
func ListPasskeySessions(userID uint64, tx *gorm.DB) ([]_db.Session, error) {
	var out []_db.Session
	err := getWriteDB(tx).Where("user_id = ? AND passkey_id IS NOT NULL AND expires_at > now()", userID).Order("last_used DESC").Find(&out).Error
	return out, err
}

// UserOwnsPasskey informa se a passkey é da conta.
func UserOwnsPasskey(passkeyID, userID uint64, tx *gorm.DB) (bool, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.Passkey{}).Where("id = ? AND user_id = ?", passkeyID, userID).Count(&n).Error
	return n > 0, err
}

// DeletePasskey apaga a passkey e as sessões abertas com ela.
func DeletePasskey(userID, passkeyID uint64, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if err := db.Where("user_id = ? AND passkey_id = ?", userID, passkeyID).Delete(&_db.Session{}).Error; err != nil {
		return err
	}
	return db.Where("id = ? AND user_id = ?", passkeyID, userID).Delete(&_db.Passkey{}).Error
}

// ---- notificações ----

// ---- perfil ----

// UpdateProfileFields aplica alterações no perfil.
func UpdateProfileFields(profileID uint64, updates map[string]interface{}, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.Profile{}).Where("id = ?", profileID).Updates(updates).Error
}

// AcceptPendingFollowers aceita todos os pedidos de seguir pendentes ao perfil.
func AcceptPendingFollowers(profileID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.ProfileFollow{}).Where("following_id = ? AND status = ?", profileID, "pending").Update("status", "accepted").Error
}

// CreateProfileRow cria o perfil.
func CreateProfileRow(profile *_db.Profile, tx *gorm.DB) error {
	return getWriteDB(tx).Create(profile).Error
}

// DeleteProfileHistory apaga o histórico do perfil (todo, ou só de uma postagem).
func DeleteProfileHistory(profileID, postID uint64, tx *gorm.DB) error {
	q := getWriteDB(tx).Where("profile_id = ?", profileID)
	if postID != 0 {
		q = q.Where("post_id = ?", postID)
	}
	return q.Delete(&_db.ProfilePostHistory{}).Error
}

// ListProfileHistory lista o histórico de postagens vistas (só de postagens não apagadas).
func ListProfileHistory(profileID uint64, page, limit int, tx *gorm.DB) ([]_db.ProfilePostHistory, error) {
	var rows []_db.ProfilePostHistory
	err := getWriteDB(tx).Joins("JOIN posts ON posts.id = profile_post_histories.post_id AND posts.deleted = false").
		Where("profile_post_histories.profile_id = ?", profileID).
		Order("profile_post_histories.at DESC, profile_post_histories.post_id DESC").
		Offset(page * limit).Limit(limit).Find(&rows).Error
	return rows, err
}

// ListProfileBlocks lista os bloqueios do perfil.
func ListProfileBlocks(profileID uint64, page, limit int, tx *gorm.DB) ([]_db.ProfileBlock, error) {
	var out []_db.ProfileBlock
	err := getWriteDB(tx).Preload("Blocked").Where("blocker_id = ?", profileID).Order("created_at DESC").Offset(page * limit).Limit(limit).Find(&out).Error
	return out, err
}

// ListUserVerificationRequests devolve o pedido de verificação mais recente da conta (lista com 0 ou 1).
func ListUserVerificationRequests(userID uint64, tx *gorm.DB) ([]_db.VerificationRequest, error) {
	var out []_db.VerificationRequest
	err := getWriteDB(tx).Where("user_id = ?", userID).Order("created_at DESC, id DESC").Limit(1).Find(&out).Error
	return out, err
}

// LockUserForVerification trava por conta (advisory lock) e conta os pedidos de verificação recentes.
func CountRecentVerificationRequests(userID uint64, since time.Time, tx *gorm.DB) (int64, error) {
	db := getWriteDB(tx)
	if err := db.Exec("SELECT pg_advisory_xact_lock(?)", int64(userID)).Error; err != nil {
		return 0, err
	}
	var n int64
	err := db.Model(&_db.VerificationRequest{}).Where("user_id = ? AND created_at > ?", userID, since).Count(&n).Error
	return n, err
}

// LockProfileUsernameChange trava o perfil e conta as trocas de username desde a data.
func CountRecentUsernameChanges(profileID uint64, since time.Time, tx *gorm.DB) (int64, error) {
	db := getWriteDB(tx)
	if err := db.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "username-change:"+uitoa(profileID)).Error; err != nil {
		return 0, err
	}
	var n int64
	err := db.Model(&_db.UsernameChange{}).Where("profile_id = ? AND created_at > ?", profileID, since).Count(&n).Error
	return n, err
}

func uitoa(v uint64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}

// ChangeProfileUsername aplica as alterações do perfil e registra a troca. duplicate é true se o username já existe.
func ChangeProfileUsername(profileID uint64, updates map[string]interface{}, change *_db.UsernameChange, tx *gorm.DB) (duplicate bool, err error) {
	db := getWriteDB(tx)
	if e := db.Model(&_db.Profile{}).Where("id = ?", profileID).Updates(updates).Error; e != nil {
		return strings.Contains(e.Error(), "duplicate key"), e
	}
	return false, db.Create(change).Error
}

// ---- reconhecimentos ----

// GetReceivedAcknowledgment devolve o reconhecimento recebido pelo perfil; ID == 0 se não existir.
func GetReceivedAcknowledgment(ackID, receiverID uint64, tx *gorm.DB) (*_db.Acknowledgment, error) {
	var ack _db.Acknowledgment
	err := getWriteDB(tx).Where("id = ? AND receiver_id = ?", ackID, receiverID).Limit(1).Find(&ack).Error
	return &ack, err
}

// DeleteAcknowledgment apaga o reconhecimento.
func DeleteAcknowledgment(id uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Delete(&_db.Acknowledgment{}, id).Error
}

// ApproveAcknowledgment marca o reconhecimento como aprovado.
func ApproveAcknowledgment(id uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.Acknowledgment{}).Where("id = ?", id).Update("is_approved", true).Error
}

// UnapproveAcknowledgment devolve o reconhecimento aos pendentes, fora do perfil.
func UnapproveAcknowledgment(id uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.Acknowledgment{}).Where("id = ?", id).Update("is_approved", false).Error
}

// ListReceivedAcknowledgments lista os reconhecimentos recebidos (status: pending, approved ou outro = todos).
func ListReceivedAcknowledgments(receiverID uint64, status string, page, limit int, tx *gorm.DB) ([]_db.Acknowledgment, error) {
	q := getWriteDB(tx).Where("receiver_id = ?", receiverID)
	switch status {
	case "pending":
		q = q.Where("is_approved = false")
	case "approved":
		q = q.Where("is_approved = true")
	}
	var list []_db.Acknowledgment
	err := q.Preload("Sender").
		Preload("Comments", func(q *gorm.DB) *gorm.DB { return q.Order("created_at ASC") }).
		Preload("Comments.Author").
		Order("created_at DESC").Offset(page * limit).Limit(limit).Find(&list).Error
	return list, err
}

// ---- GitHub ----

// CountGithubIntegrations conta as integrações do perfil.
func CountGithubIntegrations(profileID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getWriteDB(tx).Model(&_db.GithubIntegration{}).Where("profile_id = ?", profileID).Count(&n).Error
	return n, err
}

// CreateGithubIntegration cria a integração.
func CreateGithubIntegration(g *_db.GithubIntegration, tx *gorm.DB) error {
	return getWriteDB(tx).Create(g).Error
}

// GetGithubIntegration devolve a integração; ID == 0 se não existir.
func GetGithubIntegration(id uint64, tx *gorm.DB) (*_db.GithubIntegration, error) {
	var g _db.GithubIntegration
	err := getWriteDB(tx).Where("id = ?", id).Limit(1).Find(&g).Error
	return &g, err
}

// ListGithubIntegrations lista as integrações do perfil.
func ListGithubIntegrations(profileID uint64, tx *gorm.DB) ([]_db.GithubIntegration, error) {
	var out []_db.GithubIntegration
	err := getWriteDB(tx).Where("profile_id = ?", profileID).Order("created_at DESC").Find(&out).Error
	return out, err
}

// DeleteGithubIntegration apaga a integração do perfil; retorna as linhas afetadas.
func DeleteGithubIntegration(id, profileID uint64, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Where("id = ? AND profile_id = ?", id, profileID).Delete(&_db.GithubIntegration{})
	return res.RowsAffected, res.Error
}

// ---- login social ----

// GetUserOAuthLink devolve o vínculo social; UserID == 0 se não existir.
func GetUserOAuthLink(provider, providerID string, tx *gorm.DB) (*_db.UserOAuth, error) {
	var link _db.UserOAuth
	err := getWriteDB(tx).Where("provider = ? AND provider_id = ?", provider, providerID).Limit(1).Find(&link).Error
	return &link, err
}

// CreateUserOAuthLink cria o vínculo social.
func CreateUserOAuthLink(userID uint64, provider, providerID string, tx *gorm.DB) error {
	return getWriteDB(tx).Create(&_db.UserOAuth{UserID: userID, Provider: provider, ProviderID: providerID, CreatedAt: time.Now()}).Error
}

// ---- OAuth2 (apps do desenvolvedor) ----

// GetOAuthGrantRow devolve a autorização conta/app; ID == 0 se não existir.
func GetOAuthGrantRow(userID, appID uint64, tx *gorm.DB) (*_db.OAuthGrant, error) {
	var grant _db.OAuthGrant
	err := getWriteDB(tx).Where("user_id = ? AND app_id = ?", userID, appID).Limit(1).Find(&grant).Error
	return &grant, err
}

// ListUserOAuthGrants lista as autorizações da conta, com o app.
func ListUserOAuthGrants(userID uint64, tx *gorm.DB) ([]_db.OAuthGrant, error) {
	var out []_db.OAuthGrant
	err := getWriteDB(tx).Preload("App").Where("user_id = ?", userID).Order("created_at DESC").Find(&out).Error
	return out, err
}

// LockUserAndCountOAuthApps trava a conta e conta os apps dela.
func LockUserAndCountOAuthApps(userID uint64, tx *gorm.DB) (int64, error) {
	db := getWriteDB(tx)
	if err := db.Exec("SELECT id FROM users WHERE id = ? FOR UPDATE", userID).Error; err != nil {
		return 0, err
	}
	var n int64
	err := db.Model(&_db.OAuthApp{}).Where("owner_id = ?", userID).Count(&n).Error
	return n, err
}

// OAuthAppUsernameTaken trava o nome e informa se já existe app com ele.
func OAuthAppUsernameTaken(lcUsername string, tx *gorm.DB) (bool, error) {
	db := getWriteDB(tx)
	if err := db.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "oauth-app:"+lcUsername).Error; err != nil {
		return false, err
	}
	var n int64
	err := db.Model(&_db.OAuthApp{}).Where("lc_username = ?", lcUsername).Count(&n).Error
	return n > 0, err
}

// CreateOAuthApp cria o app.
func CreateOAuthApp(app *_db.OAuthApp, tx *gorm.DB) error {
	return getWriteDB(tx).Omit("Owner").Create(app).Error
}

// ListOwnOAuthApps lista os apps ativos da conta.
func ListOwnOAuthApps(ownerID uint64, tx *gorm.DB) ([]_db.OAuthApp, error) {
	var apps []_db.OAuthApp
	err := getWriteDB(tx).Where("owner_id = ? AND deleted_at IS NULL", ownerID).Order("id").Find(&apps).Error
	return apps, err
}

// LockOwnOAuthApp trava e devolve o app ativo da conta; ID == 0 se não existir.
func LockOwnOAuthApp(id, ownerID uint64, tx *gorm.DB) (*_db.OAuthApp, error) {
	var app _db.OAuthApp
	err := getWriteDB(tx).Raw("SELECT * FROM o_auth_apps WHERE id = ? AND owner_id = ? AND deleted_at IS NULL FOR UPDATE", id, ownerID).Scan(&app).Error
	return &app, err
}

// SoftDeleteOAuthApp marca o app como apagado e zera o segredo.
func SoftDeleteOAuthApp(id uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.OAuthApp{}).Where("id = ?", id).Updates(map[string]any{"deleted_at": time.Now(), "secret_hash": ""}).Error
}

// SetOAuthAppSecret troca o hash do segredo do app.
func SetOAuthAppSecret(id uint64, hash string, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.OAuthApp{}).Where("id = ?", id).Update("secret_hash", hash).Error
}

// GetOAuthCodeByHash devolve o código de autorização do app; Hash vazio se não existir.
func GetOAuthCodeByHash(hash string, appID uint64, tx *gorm.DB) (*_db.OAuthCode, error) {
	var code _db.OAuthCode
	err := getWriteDB(tx).Where("hash = ? AND app_id = ?", hash, appID).Limit(1).Find(&code).Error
	return &code, err
}

// UseOAuthCode marca o código como usado; false se já tinha sido usado.
func UseOAuthCode(hash string, tx *gorm.DB) (bool, error) {
	res := getWriteDB(tx).Model(&_db.OAuthCode{}).Where("hash = ? AND used_at IS NULL", hash).Update("used_at", time.Now())
	return res.RowsAffected > 0, res.Error
}

// GetOAuthRefreshToken devolve o refresh token válido do app; Hash vazio se não existir.
func GetOAuthRefreshToken(hash string, appID uint64, tx *gorm.DB) (*_db.OAuthToken, error) {
	var t _db.OAuthToken
	err := getWriteDB(tx).Where("hash = ? AND kind = ? AND app_id = ? AND expires_at > now()", hash, OAuthRefresh, appID).Limit(1).Find(&t).Error
	return &t, err
}

// RevokeOAuthTokenOnce revoga o token; false se já estava revogado.
func RevokeOAuthTokenOnce(hash string, tx *gorm.DB) (bool, error) {
	res := getWriteDB(tx).Model(&_db.OAuthToken{}).Where("hash = ? AND revoked_at IS NULL", hash).Update("revoked_at", time.Now())
	return res.RowsAffected > 0, res.Error
}

// GetOAuthTokenByHash devolve o token do app; Hash vazio se não existir.
func GetOAuthTokenByHash(hash string, appID uint64, tx *gorm.DB) (*_db.OAuthToken, error) {
	var t _db.OAuthToken
	err := getWriteDB(tx).Where("hash = ? AND app_id = ?", hash, appID).Limit(1).Find(&t).Error
	return &t, err
}

// RevokeOAuthToken revoga o token.
func RevokeOAuthToken(hash string, tx *gorm.DB) error {
	return getWriteDB(tx).Model(&_db.OAuthToken{}).Where("hash = ?", hash).Update("revoked_at", time.Now()).Error
}

// ListMemberCommunitiesForOAuth lista as comunidades visíveis ao app em que a conta é membro ativa (name vazio: todas).
func ListMemberCommunitiesForOAuth(userID uint64, name string, tx *gorm.DB) ([]_db.Community, error) {
	q := getWriteDB(tx).Joins("JOIN community_members m ON m.community_id = communities.id AND m.status = ?", db_enums.CommunityMemberStatusTypeActive).
		Joins("JOIN users u ON u.profile_id = m.profile_id AND u.id = ?", userID).
		Where("communities.visibility IN ?", []db_enums.CommunityVisibilityType{db_enums.CommunityVisibilityTypePublic, db_enums.CommunityVisibilityTypeAuthed})
	if name != "" {
		q = q.Where("communities.lc_name = ?", strings.ToLower(name))
	}
	var all []_db.Community
	err := q.Order("communities.lc_name").Find(&all).Error
	return all, err
}

// ListChannelPosts lista as postagens do canal, com perfil e fragmentos.
func ListChannelPosts(communityID, channelID uint64, page, limit int, tx *gorm.DB) ([]_db.Post, error) {
	var posts []_db.Post
	err := getWriteDB(tx).Where("community_id = ? AND community_channel_id = ? AND deleted = false", communityID, channelID).
		Preload("Profile").Preload("Fragments").Preload("Fragments.Options").
		Order("created_at DESC, id DESC").Offset(page * limit).Limit(limit).Find(&posts).Error
	return posts, err
}

// DeleteSessionOfUser apaga a sessão da conta (fora de transação, sem tx).
func DeleteSessionOfUser(sessionID, userID uint64) {
	_, _ = DeleteUserSession(sessionID, userID, nil)
}

// CountUnreadNotificationsReadDB conta as não lidas usando o banco de leitura.
func CountUnreadNotificationsReadDB(profileID uint64) (int64, error) {
	return CountUnreadNotifications(profileID, getReadDB(nil))
}

// GetNotificationWithActor devolve a notificação do perfil com o autor; ID == 0 se não existir.
func GetNotificationWithActor(id, profileID uint64, tx *gorm.DB) (*_db.Notification, error) {
	var n _db.Notification
	err := getReadDB(tx).Preload("Actor").Where("id = ? AND profile_id = ?", id, profileID).Limit(1).Find(&n).Error
	return &n, err
}

// VerifyUserEmail confirma o e-mail da conta; retorna as linhas afetadas.
func VerifyUserEmail(userID uint64, email string, tx *gorm.DB) (int64, error) {
	res := getWriteDB(tx).Model(&_db.User{}).Where("id = ? AND email = ?", userID, email).Update("email_verified", true)
	return res.RowsAffected, res.Error
}

// CreateUserPunishment grava a punição.
func CreateUserPunishment(p *_db.UserPunishment, tx *gorm.DB) error {
	return getWriteDB(tx).Omit("User", "Punisher").Create(p).Error
}

// SaveOAuthApp grava o app (sem tocar no dono).
func SaveOAuthApp(app *_db.OAuthApp, tx *gorm.DB) error {
	return getWriteDB(tx).Omit("Owner").Save(app).Error
}

// CreateOAuthCode grava o código de autorização.
func CreateOAuthCode(code *_db.OAuthCode, tx *gorm.DB) error {
	return getWriteDB(tx).Omit("User", "App").Create(code).Error
}

// CreateVerificationRequest grava o pedido de verificação.
func CreateVerificationRequest(req *_db.VerificationRequest, tx *gorm.DB) error {
	return getWriteDB(tx).Omit("User").Create(req).Error
}
