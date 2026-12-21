package guard

import (
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

const (
	UsernameTaken   = 1004 // O username do pedido já está em uso
	UsernameChanged = 1005 // O username mudou depois do pedido de verificação
)

// ---- Contas ----

type PunishBody struct {
	Type     db_enums.PunishmentType `json:"type" binding:"required,oneof=WARN SUSPEND BAN"`
	Reason   string                  `json:"reason" binding:"required,max=500"`
	Level    uint8                   `json:"level" binding:"max=4"`
	Duration int                     `json:"duration_minutes" binding:"min=0,max=525600"`
}

var RoleNames = map[string]db_enums.UserRole{
	"MEMBER":    db_enums.UserRoleMember,
	"MODERATOR": db_enums.UserRoleModerator,
	"ADMIN":     db_enums.UserRoleAdmin,
}

// ---- Convites ----

// Não há limite de convites por usuário; isto só impede que um pedido sozinho esgote a memória.
const MaxInvitesPerRequest = 1000

// InviteQuantity lê {quantity} (padrão 1).
func InviteQuantity(c *gin.Context) (int, bool) {
	body := struct {
		Quantity *int `json:"quantity"`
	}{}
	if !shared.BindJSON(c, &body) {
		return 0, false
	}
	if body.Quantity == nil {
		return 1, true
	}
	if *body.Quantity < 1 || *body.Quantity > MaxInvitesPerRequest {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return 0, false
	}
	return *body.Quantity, true
}

// InviteOwner resolve o :username da rota para a conta.
func InviteOwner(c *gin.Context, tx *gorm.DB) (*tables.User, *tables.Profile, error) {
	profile, err := db_helpers.GetProfileByUsername(c.Param("username"), tx)
	if err != nil {
		return nil, nil, err
	}
	if profile == nil {
		return nil, nil, shared.Err(http.StatusNotFound, TargetNotFound)
	}
	user, err := db_helpers.GetUserByProfile(*profile, tx)
	if err != nil {
		return nil, nil, err
	}
	if user == nil || user.ID == db_enums.DeletedUserID {
		return nil, nil, shared.Err(http.StatusNotFound, TargetNotFound)
	}
	return user, profile, nil
}

// ---- Beta flags ----

// BetaFlagParam lê :flag da rota; flag que não existe é 400.
func BetaFlagParam(c *gin.Context) (db_enums.BetaFlag, bool) {
	flag := db_enums.BetaFlag(c.Param("flag"))
	if !flag.Valid() {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return "", false
	}
	return flag, true
}

// BetaFlagTarget resolve :username para um perfil de conta (não organização, não apagado).
func BetaFlagTarget(c *gin.Context, tx *gorm.DB) (*tables.Profile, error) {
	_, profile, err := InviteOwner(c, tx)
	return profile, err
}

// ---- Pedidos (organização e verificação) ----

type ReviewBody struct {
	Status db_enums.RequestStatus `json:"status"`
	Note   string                 `json:"note"`
}

func BindReview(c *gin.Context) (uint64, ReviewBody, bool) {
	var body ReviewBody
	id, ok := shared.ParamID(c, "id", TargetNotFound)
	if !ok {
		return 0, body, false
	}
	if c.ShouldBindJSON(&body) != nil || (body.Status != db_enums.RequestStatusApproved && body.Status != db_enums.RequestStatusRejected) ||
		utf8.RuneCountInString(body.Note) > 1000 {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return 0, body, false
	}
	return id, body, true
}

func QueryStatus(c *gin.Context) (db_enums.RequestStatus, bool) {
	status := db_enums.RequestStatus(strings.ToUpper(c.DefaultQuery("status", string(db_enums.RequestStatusPending))))
	if !status.Valid() {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return status, false
	}
	return status, true
}

// LockPending trava o pedido. dest é um ponteiro para o pedido.
func LockPending(tx *gorm.DB, dest any, id uint64) error {
	found, err := db_helpers.LockByID(dest, id, tx)
	if err != nil {
		return err
	}
	if !found {
		return shared.Err(http.StatusNotFound, TargetNotFound)
	}
	return nil
}

func ProfileOfUser(userID uint64, tx *gorm.DB) (*tables.Profile, error) {
	user, err := db_helpers.GetUserByID(userID, tx)
	if err != nil {
		return nil, err
	}
	return db_helpers.GetProfileByUser(user, tx)
}

// NotifyUser avisa o perfil da conta, se ela tiver um.
func NotifyUser(userID uint64, data tables.NotificationDetails, tx *gorm.DB) error {
	profile, err := ProfileOfUser(userID, tx)
	if err != nil || profile == nil {
		return err
	}
	return db_helpers.Notify(profile.ID, db_enums.NotificationModeration, nil, nil, data, tx)
}

// ---- Postagens ----

// PostForModeration carrega a postagem :id; apagada pela conta excluída conta como inexistente.
func PostForModeration(id uint64, tx *gorm.DB) (*tables.Post, error) {
	post, err := db_helpers.GetPostForModeration(id, tx)
	if err != nil {
		return nil, err
	}
	if post == nil || post.ID == 0 || post.ProfileID == db_enums.DeletedProfileID {
		return nil, shared.Err(http.StatusNotFound, api_errors.InvalidPost)
	}
	return post, nil
}

// ---- Suspensão de organização e comunidade ----
// Contas são suspensas em /moderation/users/:username/punishments.

type SuspendBody struct {
	Reason   string `json:"reason" binding:"required,max=500"`
	Duration int    `json:"duration_minutes" binding:"min=0,max=525600"` // 0: até um Admin tirar
}

func OrganizationTarget(c *gin.Context, tx *gorm.DB) (*tables.Organization, error) {
	id, err := strconvParamID(c, "id")
	if err != nil {
		return nil, err
	}
	org, err := db_helpers.GetOrganizationByID(id, tx)
	if err != nil {
		return nil, err
	}
	if org == nil {
		return nil, shared.Err(http.StatusNotFound, TargetNotFound)
	}
	return org, nil
}

func CommunityTarget(c *gin.Context, tx *gorm.DB) (*tables.Community, error) {
	community, err := db_helpers.GetCommunityByName(strings.TrimSpace(c.Param("name")), tx)
	if err != nil {
		return nil, err
	}
	if community == nil {
		return nil, shared.Err(http.StatusNotFound, TargetNotFound)
	}
	return community, nil
}

// SuspendUpdates monta a suspensão: sem duração, vale até um Admin tirar.
func SuspendUpdates(body SuspendBody) map[string]any {
	now := time.Now()
	updates := map[string]any{"suspended_at": now, "suspended_until": nil, "suspension_reason": body.Reason}
	if body.Duration > 0 {
		updates["suspended_until"] = now.Add(time.Duration(body.Duration) * time.Minute)
	}
	return updates
}

// LiftUpdates tira a suspensão.
func LiftUpdates() map[string]any {
	return map[string]any{"suspended_at": nil, "suspended_until": nil, "suspension_reason": ""}
}

func strconvParamID(c *gin.Context, name string) (uint64, error) {
	id, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || id == 0 {
		return 0, shared.Err(http.StatusNotFound, TargetNotFound)
	}
	return id, nil
}

// ---- Verificação ----

// VerificationProfile resolve :username para o perfil e diz se ele é de organização.
func VerificationProfile(c *gin.Context, tx *gorm.DB) (*tables.Profile, bool, error) {
	profile, err := db_helpers.GetProfileByUsername(c.Param("username"), tx)
	if err != nil {
		return nil, false, err
	}
	if profile == nil || profile.ID == db_enums.DeletedProfileID {
		return nil, false, shared.Err(http.StatusNotFound, TargetNotFound)
	}
	org, err := db_helpers.GetOrganizationByProfile(*profile, tx)
	if err != nil {
		return nil, false, err
	}
	return profile, org != nil, nil
}

// ApplyProfileVerification grava o selo, avisa o perfil e registra na auditoria.
func ApplyProfileVerification(tx *gorm.DB, actorID uint64, profile *tables.Profile, v db_enums.VerificationType, reason string) error {
	if err := db_helpers.SetProfileVerification(profile.ID, v, tx); err != nil {
		return err
	}
	db_helpers.TryNotify(profile.ID, db_enums.NotificationModeration, nil, nil, tables.NotificationDetails{Action: "verification_changed", Verification: string(v)}, tx)
	return Audit(tx, actorID, "verification_changed", tables.AuditDetails{TargetProfileID: &profile.ID, TargetUsername: profile.Username, Verification: string(v), Reason: reason})
}

// AppTarget resolve :id para o app.
func AppTarget(c *gin.Context, tx *gorm.DB) (*tables.App, error) {
	id, err := strconvParamID(c, "id")
	if err != nil {
		return nil, shared.Err(http.StatusNotFound, api_errors.InvalidApp)
	}
	app, err := db_helpers.GetAppByID(id, tx)
	if err != nil {
		return nil, err
	}
	if app == nil {
		return nil, shared.Err(http.StatusNotFound, api_errors.InvalidApp)
	}
	return app, nil
}
