package db_helpers

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/errorz"
)

const (
	MaxAppsPerCommunity       = 20  // Apps instalados em cada comunidade
	MaxCommunitiesPerApp      = 40  // Comunidades de um app comum
	MaxCommunitiesVerifiedApp = 130 // Teto de um app verificado
	MaxAppsPerOrganization    = 50
	MaxAppGatewaySessions     = 150 // Acima disso o token é invalidado
	AppTokenInvalidatedAction = "app_token_invalidated"
	appSecretLength           = 40
	appUserEmailDomain        = "@apps.invalid"
	appProtectedRolePosition  = 253
)

func appErr(status, code int) error { return &errorz.TypedTxErr{Status: status, Code: code} }

// ---- Leitura ----

// GetAppByID devolve o app (com o perfil); nil se não existir.
func GetAppByID(id uint64, tx *gorm.DB) (*_db.App, error) {
	var app _db.App
	err := getReadDB(tx).Preload("Profile").Where("id = ?", id).Limit(1).Find(&app).Error
	if err != nil || app.ID == 0 {
		return nil, err
	}
	return &app, nil
}

// GetAppByUsername devolve o app pelo username do perfil (sem diferenciar maiúsculas); nil se não existir.
func GetAppByUsername(username string, tx *gorm.DB) (*_db.App, error) {
	var app _db.App
	err := getReadDB(tx).Preload("Profile").
		Joins("JOIN profiles ON profiles.id = apps.profile_id").
		Where("profiles.lc_username = ?", strings.ToLower(username)).Limit(1).Find(&app).Error
	if err != nil || app.ID == 0 {
		return nil, err
	}
	return &app, nil
}

// GetAppByProfileID devolve o app dono do perfil; nil se o perfil não for de app.
func GetAppByProfileID(profileID uint64, tx *gorm.DB) (*_db.App, error) {
	var app _db.App
	err := getReadDB(tx).Where("profile_id = ?", profileID).Limit(1).Find(&app).Error
	if err != nil || app.ID == 0 {
		return nil, err
	}
	return &app, nil
}

// GetAppByUserID devolve o app da conta; nil se a conta não for de app.
func GetAppByUserID(userID uint64, tx *gorm.DB) (*_db.App, error) {
	var app _db.App
	err := getReadDB(tx).Where("user_id = ?", userID).Limit(1).Find(&app).Error
	if err != nil || app.ID == 0 {
		return nil, err
	}
	return &app, nil
}

// ListOrganizationApps lista os apps da organização.
func ListOrganizationApps(orgID uint64, page, limit int, tx *gorm.DB) ([]_db.App, error) {
	var apps []_db.App
	err := getReadDB(tx).Preload("Profile").Where("organization_id = ?", orgID).
		Order("created_at DESC, id DESC").Offset(page * limit).Limit(limit).Find(&apps).Error
	if err != nil {
		return nil, err
	}
	for i := range apps {
		if err := FillAppDetails(&apps[i], true, tx); err != nil {
			return nil, err
		}
	}
	return apps, nil
}

func CountOrganizationApps(orgID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getReadDB(tx).Model(&_db.App{}).Where("organization_id = ?", orgID).Count(&n).Error
	return n, err
}

// CountAppCommunities conta as comunidades em que o app está instalado.
func CountAppCommunities(appID uint64, tx *gorm.DB) (int64, error) {
	var n int64
	err := getReadDB(tx).Model(&_db.CommunityApp{}).Where("app_id = ?", appID).Count(&n).Error
	return n, err
}

// FillAppDetails preenche o número de comunidades e, se o app for público (ou internal), a organização.
func FillAppDetails(app *_db.App, internal bool, tx *gorm.DB) error {
	n, err := CountAppCommunities(app.ID, tx)
	if err != nil {
		return err
	}
	app.Communities = n
	if app.Public || internal {
		var username string
		err := getReadDB(tx).Model(&_db.Profile{}).Select("profiles.username").
			Joins("JOIN organizations o ON o.profile_id = profiles.id").
			Where("o.id = ?", app.OrganizationID).Limit(1).Scan(&username).Error
		if err != nil {
			return err
		}
		if username != "" {
			app.OrgUsername = &username
		}
	}
	return nil
}

// ---- Criação, token e exclusão ----

func newAppSecret() (string, error) { return extra.GenString(appSecretLength) }

// CreateApp cria a conta, o perfil (filiado à organização) e o app. Devolve o token completo, mostrado uma única vez.
func CreateApp(org *_db.Organization, creatorID uint64, username, name, bio string, public bool, permissions db_enums.CommunityPerm, tx *gorm.DB) (*_db.App, string, error) {
	n, err := CountOrganizationApps(org.ID, tx)
	if err != nil {
		return nil, "", err
	}
	if n >= MaxAppsPerOrganization {
		return nil, "", appErr(http.StatusForbidden, api_errors.LimitReached)
	}
	secret, err := newAppSecret()
	if err != nil {
		return nil, "", err
	}
	profile := _db.Profile{Username: username, LcUsername: strings.ToLower(username), Bio: bio, HideAchievements: true, IsApp: true, AffiliatedOrganizationID: &org.ID}
	if name != "" {
		profile.Name = &name
	}
	if err := tx.Create(&profile).Error; err != nil {
		return nil, "", err
	}
	now := time.Now().UTC()
	user := _db.User{
		Email: "app-" + strings.ToLower(username) + appUserEmailDomain, Password: "!", ProfileID: &profile.ID,
		EmailVerified: true, IsApp: true, TermsVersion: _db.CurrentTermsVersion, TermsAcceptedAt: &now,
	}
	if err := tx.Create(&user).Error; err != nil {
		return nil, "", err
	}
	app := _db.App{OrganizationID: org.ID, UserID: user.ID, ProfileID: profile.ID, CreatedByID: creatorID, TokenHash: extra.Sha256(secret), Public: public, RequestedPermissions: permissions}
	if err := tx.Create(&app).Error; err != nil {
		return nil, "", err
	}
	app.Profile = profile
	return &app, extra.AppTokenString(app.ID, secret), nil
}

// RotateAppToken gera um novo token e invalida o anterior. Os sockets abertos caem na próxima conferência
// (e na hora, nesta instância).
func RotateAppToken(app *_db.App, tx *gorm.DB) (string, error) {
	secret, err := newAppSecret()
	if err != nil {
		return "", err
	}
	if err := getWriteDB(tx).Model(&_db.App{}).Where("id = ?", app.ID).Update("token_hash", extra.Sha256(secret)).Error; err != nil {
		return "", err
	}
	DisconnectAppSockets(app.ID)
	return extra.AppTokenString(app.ID, secret), nil
}

// RevokeAppToken invalida o token sem criar outro.
func RevokeAppToken(appID uint64, tx *gorm.DB) error {
	if err := getWriteDB(tx).Model(&_db.App{}).Where("id = ?", appID).Update("token_hash", "").Error; err != nil {
		return err
	}
	DisconnectAppSockets(appID)
	return nil
}

// UpdateApp altera visibilidade do app e dados do perfil.
func UpdateApp(app *_db.App, public *bool, name *string, bio *string, permissions *db_enums.CommunityPerm, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if permissions != nil {
		if err := db.Model(&_db.App{}).Where("id = ?", app.ID).Update("requested_permissions", *permissions).Error; err != nil {
			return err
		}
	}
	if public != nil {
		if err := db.Model(&_db.App{}).Where("id = ?", app.ID).Update("public", *public).Error; err != nil {
			return err
		}
	}
	updates := map[string]any{}
	if name != nil {
		updates["name"] = *name
	}
	if bio != nil {
		updates["bio"] = *bio
	}
	if len(updates) > 0 {
		return db.Model(&_db.Profile{}).Where("id = ?", app.ProfileID).Updates(updates).Error
	}
	return nil
}

// DeleteApp apaga o app, a conta e o perfil (sai das comunidades e perde os cargos protegidos).
func DeleteApp(app *_db.App, tx *gorm.DB) error {
	db := getWriteDB(tx)
	DisconnectAppSockets(app.ID)
	var installs []_db.CommunityApp
	if err := db.Where("app_id = ?", app.ID).Find(&installs).Error; err != nil {
		return err
	}
	for _, in := range installs {
		if err := removeAppRole(in, db); err != nil {
			return err
		}
	}
	if err := db.Where("app_id = ?", app.ID).Delete(&_db.CommunityApp{}).Error; err != nil {
		return err
	}
	if err := db.Delete(&_db.App{}, app.ID).Error; err != nil {
		return err
	}
	if err := db.Delete(&_db.User{}, app.UserID).Error; err != nil {
		return err
	}
	return DeleteProfile(app.ProfileID, db)
}

// SetAppVerified dá ou tira o selo "App verificado" (e o limite maior de comunidades).
func SetAppVerified(app *_db.App, verified bool, tx *gorm.DB) error {
	if err := getWriteDB(tx).Model(&_db.App{}).Where("id = ?", app.ID).Update("verified", verified).Error; err != nil {
		return err
	}
	v := db_enums.VerificationNone
	if verified {
		v = db_enums.VerificationApp
	}
	return SetProfileVerification(app.ProfileID, v, tx)
}

// ---- Autenticação ----

// GetUserByAppToken confere o token e devolve a conta do app; nil se for inválido (ou invalidado).
func GetUserByAppToken(t *extra.AppToken, tx *gorm.DB) (*_db.User, error) {
	if t == nil {
		return nil, nil
	}
	var app _db.App
	if err := getReadDB(tx).Where("id = ?", t.ID).Limit(1).Find(&app).Error; err != nil || app.ID == 0 {
		return nil, err
	}
	if app.TokenHash == "" || subtle.ConstantTimeCompare([]byte(app.TokenHash), []byte(extra.Sha256(t.Secret))) != 1 {
		return nil, nil
	}
	var user _db.User
	if err := getReadDB(tx).Where("id = ?", app.UserID).Limit(1).Find(&user).Error; err != nil || user.ID == 0 {
		return nil, err
	}
	if org, err := GetOrganizationByID(app.OrganizationID, tx); err != nil || org == nil || org.IsSuspended() {
		return nil, err
	}
	return &user, nil
}

// IsAppProfile diz se o perfil é de um app.
func IsAppProfile(profileID uint64, tx *gorm.DB) (bool, error) {
	var n int64
	err := getReadDB(tx).Model(&_db.App{}).Where("profile_id = ?", profileID).Count(&n).Error
	return n > 0, err
}

// ---- Sockets do app (gateway) ----

var appSockets = struct {
	mu sync.Mutex
	m  map[uint64]map[*func()]struct{}
}{m: map[uint64]map[*func()]struct{}{}}

// RegisterAppSocket registra um socket aberto. Devolve a quantidade de sockets do app nesta instância e a
// função que o tira do registro.
func RegisterAppSocket(appID uint64, closeFn func()) (int, func()) {
	appSockets.mu.Lock()
	defer appSockets.mu.Unlock()
	if appSockets.m[appID] == nil {
		appSockets.m[appID] = map[*func()]struct{}{}
	}
	key := &closeFn
	appSockets.m[appID][key] = struct{}{}
	return len(appSockets.m[appID]), func() {
		appSockets.mu.Lock()
		defer appSockets.mu.Unlock()
		delete(appSockets.m[appID], key)
		if len(appSockets.m[appID]) == 0 {
			delete(appSockets.m, appID)
		}
	}
}

// DisconnectAppSockets fecha os sockets do app abertos nesta instância (as outras fecham na conferência periódica).
func DisconnectAppSockets(appID uint64) {
	appSockets.mu.Lock()
	var fns []func()
	for k := range appSockets.m[appID] {
		fns = append(fns, *k)
	}
	appSockets.mu.Unlock()
	for _, f := range fns {
		f()
	}
}

// AppTokenStillValid: o socket confere de tempos em tempos se o token ainda é o mesmo.
func AppTokenStillValid(t *extra.AppToken, tx *gorm.DB) bool {
	u, err := GetUserByAppToken(t, tx)
	return err == nil && u != nil
}

// InvalidateAppForOverload invalida o token do app e avisa todos os membros da organização.
func InvalidateAppForOverload(app *_db.App, tx *gorm.DB) error {
	if err := RevokeAppToken(app.ID, tx); err != nil {
		return err
	}
	var profileIDs []uint64
	err := getWriteDB(tx).Model(&_db.OrganizationMember{}).Select("u.profile_id").
		Joins("JOIN users u ON u.id = organization_members.user_id").
		Where("organization_members.organization_id = ? AND organization_members.status = ? AND u.profile_id IS NOT NULL", app.OrganizationID, "accepted").
		Scan(&profileIDs).Error
	if err != nil {
		return err
	}
	for _, pid := range profileIDs {
		TryNotify(pid, db_enums.NotificationOrganizationMembership, &app.ProfileID, nil,
			_db.NotificationDetails{Action: AppTokenInvalidatedAction, Username: app.Profile.Username, OrganizationID: &app.OrganizationID}, tx)
	}
	return nil
}

// ---- Whitelist ----

func ListAppWhitelist(appID uint64, tx *gorm.DB) ([]_db.Profile, error) {
	var out []_db.Profile
	err := getReadDB(tx).Model(&_db.Profile{}).
		Joins("JOIN users u ON u.profile_id = profiles.id").
		Joins("JOIN app_whitelists w ON w.user_id = u.id").
		Where("w.app_id = ?", appID).Order("w.created_at ASC").Find(&out).Error
	return out, err
}

func AddAppWhitelist(appID, userID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Where(_db.AppWhitelist{AppID: appID, UserID: userID}).
		Attrs(_db.AppWhitelist{CreatedAt: time.Now()}).FirstOrCreate(&_db.AppWhitelist{}).Error
}

func RemoveAppWhitelist(appID, userID uint64, tx *gorm.DB) error {
	return getWriteDB(tx).Where("app_id = ? AND user_id = ?", appID, userID).Delete(&_db.AppWhitelist{}).Error
}

// UserCanInstallApp: app público qualquer um; privado só o criador, quem gerencia apps na organização e a whitelist.
func UserCanInstallApp(user *_db.User, app *_db.App, tx *gorm.DB) bool {
	if app.Public || app.CreatedByID == user.ID {
		return true
	}
	var n int64
	if getReadDB(tx).Model(&_db.AppWhitelist{}).Where("app_id = ? AND user_id = ?", app.ID, user.ID).Count(&n).Error == nil && n > 0 {
		return true
	}
	org, err := GetOrganizationByID(app.OrganizationID, tx)
	return err == nil && org != nil && UserHaveOrganizationPerm(user, org, db_enums.OrganizationRolePermManageApps, tx)
}

// ---- Instalação ----

func ListCommunityApps(communityID uint64, tx *gorm.DB) ([]_db.App, error) {
	var apps []_db.App
	err := getReadDB(tx).Preload("Profile").
		Joins("JOIN community_apps ca ON ca.app_id = apps.id").
		Where("ca.community_id = ?", communityID).Order("ca.created_at ASC").Find(&apps).Error
	if err != nil {
		return nil, err
	}
	for i := range apps {
		if err := FillAppDetails(&apps[i], false, tx); err != nil {
			return nil, err
		}
	}
	return apps, nil
}

func GetCommunityApp(communityID, appID uint64, tx *gorm.DB) (*_db.CommunityApp, error) {
	var in _db.CommunityApp
	err := getReadDB(tx).Where("community_id = ? AND app_id = ?", communityID, appID).Limit(1).Find(&in).Error
	if err != nil || in.AppID == 0 {
		return nil, err
	}
	return &in, nil
}

// InstallApp coloca o app na comunidade como membro (@Membros e @Convidado valem como para qualquer um).
// permissions são as pedidas, já limitadas às que quem instala tem; se não forem zero cria o cargo protegido.
func InstallApp(community *_db.Community, app *_db.App, installerID uint64, permissions db_enums.CommunityPerm, tx *gorm.DB) error {
	db := getWriteDB(tx)
	if existing, err := GetCommunityApp(community.ID, app.ID, db); err != nil {
		return err
	} else if existing != nil {
		return appErr(http.StatusConflict, api_errors.MissingArgs)
	}
	var apps int64
	if err := db.Model(&_db.CommunityApp{}).Where("community_id = ?", community.ID).Count(&apps).Error; err != nil {
		return err
	}
	if apps >= MaxAppsPerCommunity {
		return appErr(http.StatusForbidden, api_errors.LimitReached)
	}
	n, err := CountAppCommunities(app.ID, db)
	if err != nil {
		return err
	}
	cap := int64(MaxCommunitiesPerApp)
	if app.Verified {
		cap = MaxCommunitiesVerifiedApp
	}
	if n >= cap {
		return appErr(http.StatusForbidden, api_errors.LimitReached)
	}
	profile := app.Profile
	if profile.ID == 0 {
		p, err := GetProfileByID(app.ProfileID, db)
		if err != nil || p == nil {
			return err
		}
		profile = *p
	}
	var member _db.CommunityMember
	err = db.Where("community_id = ? AND profile_id = ?", community.ID, profile.ID).First(&member).Error
	switch {
	case err == nil:
		if err := db.Model(&member).Update("status", db_enums.CommunityMemberStatusTypeActive).Error; err != nil {
			return err
		}
	case errors.Is(err, gorm.ErrRecordNotFound):
		if err := db.Create(&_db.CommunityMember{CommunityID: community.ID, ProfileID: profile.ID, Status: db_enums.CommunityMemberStatusTypeActive}).Error; err != nil {
			return err
		}
	default:
		return err
	}
	install := _db.CommunityApp{CommunityID: community.ID, AppID: app.ID, InstalledByID: installerID, CreatedAt: time.Now()}
	if permissions != 0 {
		role := _db.CommunityRole{CommunityID: community.ID, Name: profile.Username, Position: appProtectedRolePosition, Permissions: permissions, AppID: &app.ID}
		if err := db.Create(&role).Error; err != nil {
			return err
		}
		if err := db.Create(&_db.CommunityMemberRole{CommunityID: community.ID, ProfileID: profile.ID, CommunityRoleID: role.ID}).Error; err != nil {
			return err
		}
		install.RoleID = &role.ID
	}
	return db.Create(&install).Error
}

func removeAppRole(in _db.CommunityApp, db *gorm.DB) error {
	if in.RoleID == nil {
		return nil
	}
	return db.Delete(&_db.CommunityRole{}, *in.RoleID).Error
}

// UninstallApp tira o app da comunidade: sai (status LEFT), perde o cargo protegido e o registro.
func UninstallApp(community *_db.Community, app *_db.App, tx *gorm.DB) error {
	db := getWriteDB(tx)
	in, err := GetCommunityApp(community.ID, app.ID, db)
	if err != nil || in == nil {
		return err
	}
	if err := removeAppRole(*in, db); err != nil {
		return err
	}
	if err := db.Where("community_id = ? AND app_id = ?", community.ID, app.ID).Delete(&_db.CommunityApp{}).Error; err != nil {
		return err
	}
	return db.Model(&_db.CommunityMember{}).Where("community_id = ? AND profile_id = ?", community.ID, app.ProfileID).
		Update("status", db_enums.CommunityMemberStatusTypeLeft).Error
}

// AppLeftCommunity: o app saiu por conta própria (POST /leave); limpa a instalação e o cargo.
func AppLeftCommunity(communityID, profileID uint64, tx *gorm.DB) error {
	app, err := GetAppByProfileID(profileID, tx)
	if err != nil || app == nil {
		return err
	}
	in, err := GetCommunityApp(communityID, app.ID, tx)
	if err != nil || in == nil {
		return err
	}
	db := getWriteDB(tx)
	if err := removeAppRole(*in, db); err != nil {
		return err
	}
	return db.Where("community_id = ? AND app_id = ?", communityID, app.ID).Delete(&_db.CommunityApp{}).Error
}

// ---- Visibilidade ----

// AppInstalledIn diz se o app (pelo perfil) está instalado na comunidade.
func AppInstalledIn(profileID, communityID uint64, tx *gorm.DB) (bool, error) {
	var n int64
	err := getReadDB(tx).Model(&_db.CommunityApp{}).
		Joins("JOIN apps a ON a.id = community_apps.app_id").
		Where("a.profile_id = ? AND community_apps.community_id = ?", profileID, communityID).Count(&n).Error
	return n > 0, err
}

// ListAppInstalledCommunities devolve (id e nome) as comunidades onde o app está instalado.
func ListAppInstalledCommunities(profileID uint64, tx *gorm.DB) ([]_db.Community, error) {
	var communities []_db.Community
	err := getReadDB(tx).Model(&_db.Community{}).Select("communities.id, communities.name").
		Joins("JOIN community_apps ca ON ca.community_id = communities.id").
		Joins("JOIN apps a ON a.id = ca.app_id").
		Where("a.profile_id = ?", profileID).Find(&communities).Error
	return communities, err
}

// AppCanSeeProfile: o app só enxerga quem já interagiu com as postagens dele, ou divide com ele uma comunidade.
func AppCanSeeProfile(appProfileID, targetProfileID uint64, tx *gorm.DB) bool {
	if appProfileID == targetProfileID {
		return true
	}
	var n int64
	err := getReadDB(tx).Raw(`SELECT
		(SELECT count(*) FROM community_members a JOIN community_members b ON b.community_id = a.community_id
			WHERE a.profile_id = ? AND a.status = 'Active' AND b.profile_id = ? AND b.status = 'Active')
		+ (SELECT count(*) FROM posts c JOIN posts p ON p.id = c.parent_id WHERE p.profile_id = ? AND c.profile_id = ?)
		+ (SELECT count(*) FROM post_likes l JOIN posts p ON p.id = l.post_id WHERE p.profile_id = ? AND l.profile_id = ?)`,
		appProfileID, targetProfileID, appProfileID, targetProfileID, appProfileID, targetProfileID).Scan(&n).Error
	return err == nil && n > 0
}

// GetUserByProfileUsername devolve a conta dona do perfil pessoal com esse username; nil se não houver.
func GetUserByProfileUsername(username string, tx *gorm.DB) (*_db.User, error) {
	var user _db.User
	err := getReadDB(tx).Joins("JOIN profiles p ON p.id = users.profile_id").
		Where("p.lc_username = ?", strings.ToLower(strings.TrimSpace(username))).Limit(1).Find(&user).Error
	if err != nil || user.ID == 0 {
		return nil, err
	}
	return &user, nil
}

// notAppProfilePostCond tira das descobertas (feed "Para você", top e feed público) as postagens de app fora de
// comunidade: elas só aparecem para quem segue o app, e as de comunidade para quem está nela.
const notAppProfilePostCond = "(posts.community_id IS NOT NULL OR posts.profile_id NOT IN (SELECT profile_id FROM apps))"
