package db_helpers

import (
	"errors"
	"log"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

var ErrInviteUnavailable = errors.New("convite indisponível ou já utilizado")

// inviteUsable: não usado, não revogado e com código dentro do prazo.
const inviteUsable = "used_by_id IS NULL AND revoked_at IS NULL AND code <> '' AND code_expires_at > now()"

func InviteValid(inviteCode string, data *gorm.DB) bool {
	db := getReadDB(data)
	if db == nil {
		return true
	}
	var exists _db.Invite
	err := db.Model(&_db.Invite{}).Where("code = ?", inviteCode).Where(inviteUsable).Limit(1).Find(&exists).Error
	if err != nil {
		return false
	}
	return exists.ID != 0
}

func ConsumeInvite(inviteCode string, userID uint64, data *gorm.DB) error {
	db := getWriteDB(data)
	if db == nil {
		return nil
	}
	res := db.Model(&_db.Invite{}).
		Where("code = ?", inviteCode).Where(inviteUsable).
		Update("used_by_id", userID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrInviteUnavailable
	}
	return nil
}

// CreateInvites dá quantity convites, ainda sem código, a cada dono.
func CreateInvites(ownerIDs []uint64, quantity int, tx *gorm.DB) ([]_db.Invite, error) {
	invites := make([]_db.Invite, 0, len(ownerIDs)*quantity)
	for _, id := range ownerIDs {
		for range quantity {
			invites = append(invites, _db.Invite{OwnedByID: &id})
		}
	}
	if len(invites) == 0 {
		return invites, nil
	}
	if err := tx.Omit("OwnedBy", "UsedBy").CreateInBatches(&invites, 500).Error; err != nil {
		return nil, err
	}
	return invites, notifyInvites(ownerIDs, quantity, tx)
}

// Promoção: perfis criados até o fim de 20/02/2027 (horário de Brasília) ganham convites.
var welcomeInvitesUntil = time.Date(2027, time.February, 21, 0, 0, 0, 0, time.FixedZone("BRT", -3*3600))

const welcomeInvitesQuantity = 2

// GrantWelcomeInvites dá os convites da promoção ao dono de um perfil recém-criado (que já deve estar salvo em users.profile_id).
func GrantWelcomeInvites(userID uint64, tx *gorm.DB) error {
	if !time.Now().Before(welcomeInvitesUntil) {
		return nil
	}
	_, err := CreateInvites([]uint64{userID}, welcomeInvitesQuantity, tx)
	return err
}

// TryNotifyInviteUsed é o NotifyInviteUsed de melhor esforço.
func TryNotifyInviteUsed(userID, newProfileID uint64, tx *gorm.DB) {
	if err := tx.Transaction(func(sp *gorm.DB) error { return NotifyInviteUsed(userID, newProfileID, sp) }); err != nil {
		log.Println("convite: falha ao avisar o uso:", err)
	}
}

// NotifyInviteUsed avisa o dono do convite que a pessoa criou o perfil. Sem convite usado, nada acontece.
func NotifyInviteUsed(userID, newProfileID uint64, tx *gorm.DB) error {
	var ownerProfileID uint64
	err := tx.Table("invites").Select("u.profile_id").
		Joins("JOIN users u ON u.id = invites.owned_by_id").
		Where("invites.used_by_id = ? AND u.profile_id IS NOT NULL", userID).Limit(1).Scan(&ownerProfileID).Error
	if err != nil || ownerProfileID == 0 {
		return err
	}
	return Notify(ownerProfileID, db_enums.NotificationInviteUsed, &newProfileID, nil, _db.NotificationDetails{}, tx)
}

// notifyInvites avisa os donos. Sem autor: a notificação não diz quem deu o convite.
func notifyInvites(ownerIDs []uint64, quantity int, tx *gorm.DB) error {
	var profileIDs []uint64
	err := tx.Model(&_db.User{}).Where("id IN ? AND profile_id IS NOT NULL", ownerIDs).
		Where("NOT EXISTS (SELECT 1 FROM user_settings s WHERE s.user_id = users.id AND NOT s.notify_invites)").Pluck("profile_id", &profileIDs).Error
	if err != nil || len(profileIDs) == 0 {
		return err
	}
	now := time.Now()
	notifications := make([]_db.Notification, 0, len(profileIDs))
	for _, id := range profileIDs {
		notifications = append(notifications, _db.Notification{ProfileID: id, Type: db_enums.NotificationInviteReceived, NotificationDetails: _db.NotificationDetails{Quantity: &quantity}, CreatedAt: now})
	}
	return tx.CreateInBatches(&notifications, 500).Error
}

// Situação de um convite.
const (
	InviteAvailable = "AVAILABLE" // sem código válido: o dono pode gerar um
	InvitePending   = "PENDING"   // com código válido, esperando ser usado
	InviteUsed      = "USED"
	InviteRevoked   = "REVOKED"
)

type InviteInfo struct {
	ID            uint64       `json:"id"`
	Status        string       `json:"status"`
	Code          string       `json:"code,omitempty"`
	CodeExpiresAt *time.Time   `json:"code_expires_at,omitempty"`
	UsedBy        *_db.Profile `json:"used_by,omitempty"`
	CreatedAt     time.Time    `json:"created_at"`
}

// DescribeInvite monta a resposta. Código e prazo só aparecem enquanto o código vale.
func DescribeInvite(i _db.Invite) InviteInfo {
	info := InviteInfo{ID: i.ID, Status: InviteAvailable, CreatedAt: i.CreatedAt}
	switch {
	case i.UsedByID != nil:
		info.Status = InviteUsed
		if i.UsedBy != nil {
			info.UsedBy = i.UsedBy.Profile
		}
	case i.RevokedAt != nil:
		info.Status = InviteRevoked
	case i.Code != "" && i.CodeExpiresAt != nil && i.CodeExpiresAt.After(time.Now()):
		info.Status, info.Code, info.CodeExpiresAt = InvitePending, i.Code, i.CodeExpiresAt
	}
	return info
}

func ListInvites(ownerID uint64, page, limit int, tx *gorm.DB) ([]InviteInfo, error) {
	var invites []_db.Invite
	err := tx.Preload("UsedBy.Profile").Where("owned_by_id = ?", ownerID).
		Order("id DESC").Offset(page * limit).Limit(limit).Find(&invites).Error
	out := make([]InviteInfo, 0, len(invites))
	for _, i := range invites {
		out = append(out, DescribeInvite(i))
	}
	return out, err
}

func GetUserInvite(userID uint64, data *gorm.DB) (*_db.Invite, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var invite _db.Invite
	err := db.Where("used_by_id = ?", userID).First(&invite).Error
	if err != nil {
		return nil, err
	}
	return &invite, nil
}
