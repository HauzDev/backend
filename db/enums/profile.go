package db_enums

// ProfileAudience define quem pode fazer/ver algo relacionado a um perfil.
type ProfileAudience string

const (
	ProfileAudienceEveryone    ProfileAudience = "EVERYONE"     // Qualquer perfil
	ProfileAudienceFollowers   ProfileAudience = "FOLLOWERS"    // Quem segue o perfil (seguimento aceito)
	ProfileAudienceFriends     ProfileAudience = "FRIENDS"      // Quem segue e é seguido de volta
	ProfileAudienceBestFriends ProfileAudience = "BEST_FRIENDS" // Amigos que ambos se marcaram como melhores amigos
	ProfileAudienceNobody      ProfileAudience = "NOBODY"       // Ninguém
)

func (a ProfileAudience) Valid() bool {
	switch a {
	case ProfileAudienceEveryone, ProfileAudienceFollowers, ProfileAudienceFriends, ProfileAudienceBestFriends, ProfileAudienceNobody:
		return true
	}
	return false
}

type NotificationType string

const (
	NotificationFollow             NotificationType = "FOLLOW"
	NotificationOrganizationInvite NotificationType = "ORGANIZATION_INVITE"
	NotificationFollowRequest      NotificationType = "FOLLOW_REQUEST"
	NotificationAcknowledgment     NotificationType = "ACKNOWLEDGMENT"
	NotificationEventReminder      NotificationType = "EVENT_REMINDER" // até 3 horas antes do evento
	NotificationEventStarted       NotificationType = "EVENT_STARTED"
	NotificationEventUpdated       NotificationType = "EVENT_UPDATED"
	NotificationInviteReceived     NotificationType = "INVITE_RECEIVED"

	NotificationComment                NotificationType = "COMMENT"
	NotificationMention                NotificationType = "MENTION"
	NotificationLike                   NotificationType = "LIKE"
	NotificationRepost                 NotificationType = "REPOST"
	NotificationQuote                  NotificationType = "QUOTE"
	NotificationPollVote               NotificationType = "POLL_VOTE"
	NotificationFollowAccepted         NotificationType = "FOLLOW_ACCEPTED"
	NotificationBestFriend             NotificationType = "BEST_FRIEND"
	NotificationAcknowledgmentApproved NotificationType = "ACKNOWLEDGMENT_APPROVED"
	NotificationAcknowledgmentComment  NotificationType = "ACKNOWLEDGMENT_COMMENT"
	NotificationEventAttendee          NotificationType = "EVENT_ATTENDEE"
	NotificationOrganizationMember     NotificationType = "ORGANIZATION_MEMBER"     // convite aceito (vai para a organização)
	NotificationOrganizationMembership NotificationType = "ORGANIZATION_MEMBERSHIP" // seu cargo mudou ou você foi removido
	NotificationCommunityMember        NotificationType = "COMMUNITY_MEMBER"        // entrada ou pedido (vai para o dono)
	NotificationCommunityRequest       NotificationType = "COMMUNITY_REQUEST"       // resposta ao seu pedido
	NotificationCommunityRole          NotificationType = "COMMUNITY_ROLE"
	NotificationCommunityModeration    NotificationType = "COMMUNITY_MODERATION"
	NotificationPollEnded              NotificationType = "POLL_ENDED"  // enquete encerrada, com o resultado
	NotificationInviteUsed             NotificationType = "INVITE_USED" // alguém criou o perfil com o seu convite
)
