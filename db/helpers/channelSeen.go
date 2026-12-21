package db_helpers

import (
	"slices"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// MarkChannelSeen grava a visita ao canal.
func MarkChannelSeen(profileID, channelID uint64, data *gorm.DB) error {
	return getWriteDB(data).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "profile_id"}, {Name: "channel_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"seen_at"}),
	}).Omit("Profile", "Channel").Create(&_db.ChannelSeen{ProfileID: profileID, ChannelID: channelID, SeenAt: time.Now()}).Error
}

// MarkUnreadChannels liga Unread nos canais com postagem ou comentário de outra pessoa depois da
// última visita (ou sem nenhuma visita). channels já vem filtrado pelo que o perfil vê.
func MarkUnreadChannels(profileID uint64, channels []*_db.CommunityChannel, data *gorm.DB) error {
	if len(channels) == 0 {
		return nil
	}
	ids := make([]uint64, len(channels))
	for i, ch := range channels {
		ids[i] = ch.ID
	}
	var unread []uint64
	err := getReadDB(data).Raw(`SELECT DISTINCT p.community_channel_id FROM posts p
		LEFT JOIN channel_seens s ON s.profile_id = ? AND s.channel_id = p.community_channel_id
		WHERE p.community_channel_id IN ? AND p.deleted = false AND p.profile_id <> ?
		AND (s.seen_at IS NULL OR p.created_at > s.seen_at)`, profileID, ids, profileID).Scan(&unread).Error
	for _, ch := range channels {
		ch.Unread = slices.Contains(unread, ch.ID)
	}
	return err
}

// MarkChannelsSeen grava a visita a todos os canais de uma vez ("marcar como lido").
func MarkChannelsSeen(profileID uint64, channels []*_db.CommunityChannel, data *gorm.DB) error {
	for _, ch := range channels {
		if err := MarkChannelSeen(profileID, ch.ID, data); err != nil {
			return err
		}
	}
	return nil
}

// MarkUnreadCommunities liga Unread nas comunidades em que algum canal que o perfil vê tem novidade.
func MarkUnreadCommunities(profile *_db.Profile, communities []_db.Community, data *gorm.DB) error {
	for i := range communities {
		community := &communities[i]
		member, err := GetCommunityMemberByProfile(community, profile, data)
		if err != nil {
			return err
		}
		channels, err := ListCommunityChannels(community, member, data)
		if err != nil {
			return err
		}
		forums := channels[:0:0]
		for _, ch := range channels {
			if ch.Type == db_enums.CommunityChannelTypeForum {
				forums = append(forums, ch)
			}
		}
		if err := MarkUnreadChannels(profile.ID, forums, data); err != nil {
			return err
		}
		for _, ch := range forums {
			if ch.Unread {
				community.Unread = true
				break
			}
		}
	}
	return nil
}
