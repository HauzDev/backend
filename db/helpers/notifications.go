package db_helpers

import (
	"errors"
	"log"
	"regexp"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// NotificationPreference liga um toggle das configurações ao tipo de notificação que ele controla.
type NotificationPreference struct {
	Key     string // Nome no JSON; a coluna é "notify_" + Key
	Type    db_enums.NotificationType
	Enabled func(*_db.UserSettings) bool
}

// NotificationPreferences é a lista de toggles: todo tipo de notificação precisa estar aqui.
var NotificationPreferences = []NotificationPreference{
	{"follows", db_enums.NotificationFollow, func(s *_db.UserSettings) bool { return s.NotifyFollows }},
	{"follow_requests", db_enums.NotificationFollowRequest, func(s *_db.UserSettings) bool { return s.NotifyFollowRequests }},
	{"follow_accepted", db_enums.NotificationFollowAccepted, func(s *_db.UserSettings) bool { return s.NotifyFollowAccepted }},
	{"best_friends", db_enums.NotificationBestFriend, func(s *_db.UserSettings) bool { return s.NotifyBestFriends }},
	{"comments", db_enums.NotificationComment, func(s *_db.UserSettings) bool { return s.NotifyComments }},
	{"mentions", db_enums.NotificationMention, func(s *_db.UserSettings) bool { return s.NotifyMentions }},
	{"likes", db_enums.NotificationLike, func(s *_db.UserSettings) bool { return s.NotifyLikes }},
	{"reposts", db_enums.NotificationRepost, func(s *_db.UserSettings) bool { return s.NotifyReposts }},
	{"quotes", db_enums.NotificationQuote, func(s *_db.UserSettings) bool { return s.NotifyQuotes }},
	{"poll_votes", db_enums.NotificationPollVote, func(s *_db.UserSettings) bool { return s.NotifyPollVotes }},
	{"acknowledgments", db_enums.NotificationAcknowledgment, func(s *_db.UserSettings) bool { return s.NotifyAcknowledgments }},
	{"acknowledgment_approved", db_enums.NotificationAcknowledgmentApproved, func(s *_db.UserSettings) bool { return s.NotifyAcknowledgmentApproved }},
	{"acknowledgment_comments", db_enums.NotificationAcknowledgmentComment, func(s *_db.UserSettings) bool { return s.NotifyAcknowledgmentComments }},
	{"event_reminders", db_enums.NotificationEventReminder, func(s *_db.UserSettings) bool { return s.NotifyEventReminders }},
	{"event_started", db_enums.NotificationEventStarted, func(s *_db.UserSettings) bool { return s.NotifyEventStarted }},
	{"event_updates", db_enums.NotificationEventUpdated, func(s *_db.UserSettings) bool { return s.NotifyEventUpdates }},
	{"event_attendees", db_enums.NotificationEventAttendee, func(s *_db.UserSettings) bool { return s.NotifyEventAttendees }},
	{"invites", db_enums.NotificationInviteReceived, func(s *_db.UserSettings) bool { return s.NotifyInvites }},
	{"organization_invites", db_enums.NotificationOrganizationInvite, func(s *_db.UserSettings) bool { return s.NotifyOrganizationInvites }},
	{"organization_members", db_enums.NotificationOrganizationMember, func(s *_db.UserSettings) bool { return s.NotifyOrganizationMembers }},
	{"organization_membership", db_enums.NotificationOrganizationMembership, func(s *_db.UserSettings) bool { return s.NotifyOrganizationMembership }},
	{"community_members", db_enums.NotificationCommunityMember, func(s *_db.UserSettings) bool { return s.NotifyCommunityMembers }},
	{"community_requests", db_enums.NotificationCommunityRequest, func(s *_db.UserSettings) bool { return s.NotifyCommunityRequests }},
	{"community_roles", db_enums.NotificationCommunityRole, func(s *_db.UserSettings) bool { return s.NotifyCommunityRoles }},
	{"community_moderation", db_enums.NotificationCommunityModeration, func(s *_db.UserSettings) bool { return s.NotifyCommunityModeration }},
	{"poll_ended", db_enums.NotificationPollEnded, func(s *_db.UserSettings) bool { return s.NotifyPollEnded }},
	{"invite_used", db_enums.NotificationInviteUsed, func(s *_db.UserSettings) bool { return s.NotifyInviteUsed }},
}

// EmailPreference liga um toggle de e-mail ao tipo de aviso que ele controla.
type EmailPreference struct {
	Key     string // Nome no JSON; a coluna é o próprio Key
	Type    db_enums.NotificationType
	Enabled func(*_db.UserSettings) bool
}

// EmailPreferences é a lista de avisos que podem ir por e-mail, um toggle para cada.
var EmailPreferences = []EmailPreference{
	{"email_moderation", db_enums.NotificationModeration, func(s *_db.UserSettings) bool { return s.EmailModeration }},
	{"email_community_moderation", db_enums.NotificationCommunityModeration, func(s *_db.UserSettings) bool { return s.EmailCommunityModeration }},
	{"email_organization_invites", db_enums.NotificationOrganizationInvite, func(s *_db.UserSettings) bool { return s.EmailOrganizationInvites }},
	{"email_organization_membership", db_enums.NotificationOrganizationMembership, func(s *_db.UserSettings) bool { return s.EmailOrganizationMembership }},
	{"email_invites", db_enums.NotificationInviteReceived, func(s *_db.UserSettings) bool { return s.EmailInvites }},
}

func emailAllowed(s *_db.UserSettings, t db_enums.NotificationType) bool {
	for _, p := range EmailPreferences {
		if p.Type == t {
			return p.Enabled(s)
		}
	}
	return false
}

// EmailNotification manda o aviso por e-mail a quem ligou isso. Quem envia (e limita a frequência)
// é o pacote das rotas; sem ele, nada sai.
var EmailNotification = func(email string, userID uint64, t db_enums.NotificationType) {}

func notificationAllowed(s *_db.UserSettings, t db_enums.NotificationType) bool {
	for _, p := range NotificationPreferences {
		if p.Type == t {
			return p.Enabled(s)
		}
	}
	return true
}

// Tipos que um mesmo autor consegue repetir à vontade: enquanto houver um aviso igual não lido, não criamos outro.
var collapsedNotifications = []db_enums.NotificationType{
	db_enums.NotificationFollow, db_enums.NotificationFollowRequest, db_enums.NotificationFollowAccepted,
	db_enums.NotificationBestFriend, db_enums.NotificationLike, db_enums.NotificationRepost,
	db_enums.NotificationPollVote, db_enums.NotificationEventAttendee, db_enums.NotificationCommunityMember,
}

// Notify cria uma notificação para o perfil, respeitando as configurações de notificação do dono do perfil.
// Perfis de organização sempre recebem.
func Notify(recipientID uint64, t db_enums.NotificationType, actorID *uint64, postID *uint64, details _db.NotificationDetails, data *gorm.DB) error {
	db := getWriteDB(data)
	if db == nil {
		return errors.New("DB não disponível")
	}
	if actorID != nil && *actorID == recipientID {
		return nil
	}
	if actorID != nil {
		if blocked, err := IsBlockedBetween(*actorID, recipientID, db); err != nil || blocked {
			return err
		}
	}
	user, err := GetUserByProfile(_db.Profile{HiddenTableID: _db.HiddenTableID{ID: recipientID}}, db)
	if err != nil {
		return err
	}
	sendEmail := false
	if user != nil {
		settings, err := GetUserSettings(user.ID, db)
		if err != nil {
			return err
		}
		if !notificationAllowed(settings, t) {
			return nil
		}
		sendEmail = emailAllowed(settings, t)
	}
	if slices.Contains(collapsedNotifications, t) {
		q := db.Model(&_db.Notification{}).Where("profile_id = ? AND type = ? AND read_at IS NULL", recipientID, t)
		if actorID != nil {
			q = q.Where("actor_id = ?", *actorID)
		}
		if postID != nil {
			q = q.Where("post_id = ?", *postID)
		}
		if details.CommunityName != "" {
			q = q.Where("community_name = ?", details.CommunityName)
		}
		var n int64
		if err := q.Count(&n).Error; err != nil || n > 0 {
			return err
		}
	}
	n := _db.Notification{ProfileID: recipientID, Type: t, ActorID: actorID, PostID: postID, NotificationDetails: details, CreatedAt: time.Now()}
	if err := db.Create(&n).Error; err != nil {
		return err
	}
	if sendEmail {
		EmailNotification(user.Email, user.ID, t)
	}
	return nil
}

// TryNotify é o Notify de melhor esforço: a falha só é registrada, e o savepoint evita que ela aborte a transação.
func TryNotify(recipientID uint64, t db_enums.NotificationType, actorID *uint64, postID *uint64, details _db.NotificationDetails, tx *gorm.DB) {
	err := tx.Transaction(func(sp *gorm.DB) error {
		return Notify(recipientID, t, actorID, postID, details, sp)
	})
	if err != nil {
		log.Println("notificação: falha ao criar:", err)
	}
}

// TryNotifyPost avisa sobre uma postagem, só se o destinatário puder vê-la.
func TryNotifyPost(recipientID uint64, t db_enums.NotificationType, actorID uint64, post *_db.Post, tx *gorm.DB) {
	if recipientID == actorID || !ProfileCanSeePost(post, &_db.Profile{HiddenTableID: _db.HiddenTableID{ID: recipientID}}, tx) {
		return
	}
	TryNotify(recipientID, t, &actorID, &post.ID, _db.NotificationDetails{}, tx)
}

const maxMentions = 10

var mentionPattern = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.@/])@([A-Za-z0-9_.]+)`)

// TryNotifyMentions avisa os perfis citados com @username no texto (no máximo maxMentions).
// skip são os perfis que já recebem outro aviso desta mesma postagem.
func TryNotifyMentions(post *_db.Post, actorID uint64, tx *gorm.DB, skip ...uint64) {
	seen := map[string]bool{}
	for _, fragment := range post.Fragments {
		for _, m := range mentionPattern.FindAllStringSubmatch(fragment.Content, -1) {
			name := strings.ToLower(strings.TrimRight(m[1], "."))
			if name == "" || seen[name] || len(seen) >= maxMentions {
				continue
			}
			seen[name] = true
			profile, err := GetProfileByUsername(name, tx)
			if err != nil || profile == nil || slices.Contains(skip, profile.ID) {
				continue
			}
			TryNotifyPost(profile.ID, db_enums.NotificationMention, actorID, post, tx)
		}
	}
}
