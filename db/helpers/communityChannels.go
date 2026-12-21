package db_helpers

import (
	"errors"
	"slices"
	"sort"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	db_enums "hauz.dev/api/db/enums"

	. "hauz.dev/api/db/tables"
)

func ListCommunityChannels(community *Community, communityMember *CommunityMember, data *gorm.DB) ([]*CommunityChannel, error) {
	return getCommunityChannels(0, community, communityMember, data)
}

func GetCommunityChannelByID(channelID uint64, community *Community, communityMember *CommunityMember, data *gorm.DB) (*CommunityChannel, error) {
	if channelID == 0 {
		return nil, errors.New("ID do canal inválido")
	}
	channels, err := getCommunityChannels(channelID, community, communityMember, data)
	if err != nil || len(channels) == 0 {
		return nil, err
	}
	return channels[0], nil
}

// ErrCommunityNoAccess: o perfil não pode acessar a comunidade. É uma resposta, não uma falha do banco.
var ErrCommunityNoAccess = errors.New("Sem permissão para acessar a comunidade")

func getCommunityChannels(channelID uint64, community *Community, communityMember *CommunityMember, data *gorm.DB) ([]*CommunityChannel, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	if community == nil || community.ID == 0 {
		return nil, errors.New("Community é nulo")
	}
	var profile *Profile
	if communityMember != nil && communityMember.ProfileID != 0 {
		profile = &Profile{HiddenTableID: HiddenTableID{ID: communityMember.ProfileID}}
	}
	canAccess, err := CanProfileAccessCommunityMetadata(community, profile, db)
	if err != nil {
		return nil, err
	}
	if !canAccess {
		return nil, ErrCommunityNoAccess
	}
	var roles []CommunityRole
	var profileID uint64
	if communityMember != nil && communityMember.ProfileID != 0 {
		profileID = communityMember.ProfileID
		roles, err = GetProfileCommunityRoles(&Profile{HiddenTableID: HiddenTableID{ID: profileID}}, community, db)
	} else {
		var guest CommunityRole
		err = db.Where("community_id = ? AND position = ?", community.ID, db_enums.CommunityRoleGuest).First(&guest).Error
		roles = []CommunityRole{guest}
	}
	if err != nil {
		return nil, err
	}
	roleIDs := make([]uint64, 0, len(roles))
	for _, role := range roles {
		roleIDs = append(roleIDs, role.ID)
	}
	var channels []*CommunityChannel
	query := db.Preload("RolePerms", "community_role_id IN ?", roleIDs).
		Preload("MemberPerms", "community_id = ? AND profile_id = ?", community.ID, profileID).
		Where("community_id = ?", community.ID)
	err = query.Find(&channels).Error
	if err != nil {
		return nil, err
	}
	for _, channel := range channels {
		channel.Permissions = resolveCommunityChannelPermissions(roles, channel.RolePerms, channel.MemberPerms)
	}
	channels = filterVisibleCommunityChannels(channels)
	if channelID != 0 {
		for _, channel := range channels {
			if channel.ID == channelID {
				return []*CommunityChannel{channel}, nil
			}
		}
		return nil, nil
	}
	return channels, nil
}

func filterVisibleCommunityChannels(channels []*CommunityChannel) []*CommunityChannel {
	visibleChannelIDs := make(map[uint64]bool, len(channels))
	for _, channel := range channels {
		if channel.Type != db_enums.CommunityChannelTypeCategory &&
			ProfileHasPermissionCommunity(channel.Permissions, db_enums.CommunityPermViewChannels) {
			visibleChannelIDs[channel.ID] = true
		}
	}

	visible := make([]*CommunityChannel, 0, len(channels))
	for _, channel := range channels {
		if channel.Type != db_enums.CommunityChannelTypeCategory {
			if visibleChannelIDs[channel.ID] {
				visible = append(visible, channel)
			}
			continue
		}

		canManage := ProfileHasPermissionCommunity(channel.Permissions, db_enums.CommunityPermChannelsManage)
		hasVisibleChild := false
		for _, child := range channels {
			if child.ParentID != nil && *child.ParentID == channel.ID && visibleChannelIDs[child.ID] {
				hasVisibleChild = true
				break
			}
		}
		if canManage || hasVisibleChild {
			visible = append(visible, channel)
		}
	}
	return visible
}

func resolveCommunityChannelPermissions(roles []CommunityRole, roleOverrides []CommunityChannelRolePerm, memberOverrides []CommunityChannelMemberPerm) db_enums.CommunityPerm {
	permissions := db_enums.CommunityPerm(0)
	hasAdmin := false
	for _, role := range roles {
		permissions |= role.Permissions
		hasAdmin = hasAdmin || role.Permissions&db_enums.CommunityPermAdmin != 0
	}
	if hasAdmin {
		return permissions
	}

	sortedRoles := append([]CommunityRole(nil), roles...)
	sort.Slice(sortedRoles, func(i, j int) bool {
		if sortedRoles[i].Position == sortedRoles[j].Position {
			return sortedRoles[i].ID < sortedRoles[j].ID
		}
		return sortedRoles[i].Position < sortedRoles[j].Position
	})

	overridesByRole := make(map[uint64]CommunityChannelRolePerm, len(roleOverrides))
	for _, override := range roleOverrides {
		overridesByRole[override.CommunityRoleID] = override
	}
	resolved := db_enums.CommunityPerm(0)
	for _, role := range sortedRoles {
		override, ok := overridesByRole[role.ID]
		if !ok {
			continue
		}
		denied := override.DeniedPerms &^ (resolved | db_enums.CommunityPermAdmin)
		allowed := override.AllowedPerms &^ (resolved | denied | db_enums.CommunityPermAdmin)
		permissions &^= denied
		permissions |= allowed
		resolved |= denied | allowed
	}

	for _, override := range memberOverrides {
		denied := override.DeniedPerms &^ db_enums.CommunityPermAdmin
		allowed := override.AllowedPerms &^ (denied | db_enums.CommunityPermAdmin)
		permissions &^= denied
		permissions |= allowed
	}
	return permissions
}

// MoveCommunityChannel põe o canal antes ou depois de target; com target 0, no fim da lista.
// A categoria (parent) passa a ser a informada. As posições existentes são só redistribuídas,
// então o que for criado depois continua indo para o fim.
func MoveCommunityChannel(communityID, channelID uint64, parent *uint64, target uint64, after bool, data *gorm.DB) error {
	db := getWriteDB(data)
	if db == nil {
		return errors.New("DB não disponível")
	}
	var channels []CommunityChannel
	if err := db.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id", "position").
		Where("community_id = ?", communityID).Order("position ASC, id ASC").Find(&channels).Error; err != nil {
		return err
	}
	order := make([]uint64, 0, len(channels))
	for _, channel := range channels {
		if channel.ID != channelID {
			order = append(order, channel.ID)
		}
	}
	at := len(order)
	if target != 0 {
		if at = slices.Index(order, target); at < 0 {
			return errors.New("canal de destino não encontrado")
		}
		if after {
			at++
		}
	}
	order = slices.Insert(order, at, channelID)

	current := make(map[uint64]uint64, len(channels))
	for _, channel := range channels {
		current[channel.ID] = channel.Position
	}
	for i, id := range order {
		updates := map[string]any{}
		if position := channels[i].Position; current[id] != position {
			updates["position"] = position
		}
		if id == channelID {
			updates["parent_id"] = parent
		}
		if len(updates) == 0 {
			continue
		}
		if err := db.Model(&CommunityChannel{}).Where("id = ? AND community_id = ?", id, communityID).Updates(updates).Error; err != nil {
			return err
		}
	}
	return nil
}
