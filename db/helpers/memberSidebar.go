package db_helpers

import (
	"slices"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
)

// MemberSidebarLimit: acima disso a barra lista só quem está online.
const MemberSidebarLimit = 1000

type MemberSidebar struct {
	Total      int64                  `json:"total"`  // membros da comunidade
	Online     int64                  `json:"online"` // membros online agora
	OnlineOnly bool                   `json:"online_only"`
	Members    []*_db.CommunityMember `json:"members"` // com channel_id, só quem vê o canal
	// HoistedRoles: cargos exibidos separadamente, do mais alto ao mais baixo.
	HoistedRoles []_db.CommunityRole `json:"hoisted_roles"`
}

// BuildMemberSidebar monta a lista lateral. channelID 0: todos os membros.
// Presença individual só para quem está logado (viewerID != 0) e sem bloqueio entre os dois.
func BuildMemberSidebar(community *_db.Community, channelID, viewerID uint64, data *gorm.DB) (*MemberSidebar, error) {
	db := getReadDB(data)
	var members []_db.CommunityMember
	if err := db.Select("community_id", "profile_id", "joined_at").
		Where("community_id = ? AND status = ?", community.ID, db_enums.CommunityMemberStatusTypeActive).
		Order("joined_at ASC, profile_id ASC").Find(&members).Error; err != nil {
		return nil, err
	}
	var roles []_db.CommunityRole
	if err := db.Where("community_id = ?", community.ID).Order("position ASC").Find(&roles).Error; err != nil {
		return nil, err
	}
	var links []_db.CommunityMemberRole
	if err := db.Where("community_id = ?", community.ID).Find(&links).Error; err != nil {
		return nil, err
	}
	byID := map[uint64]_db.CommunityRole{}
	var base []_db.CommunityRole // cargos que todo membro tem
	for _, role := range roles {
		byID[role.ID] = role
		if role.Position == db_enums.CommunityRoleMember || role.Position == db_enums.CommunityRoleGuest {
			base = append(base, role)
		}
	}
	assigned := map[uint64][]_db.CommunityRole{}
	for _, link := range links {
		if role, ok := byID[link.CommunityRoleID]; ok && role.Position != db_enums.CommunityRoleMember && role.Position != db_enums.CommunityRoleGuest {
			assigned[link.ProfileID] = append(assigned[link.ProfileID], role)
		}
	}

	ids := make([]uint64, len(members))
	for i, m := range members {
		ids[i] = m.ProfileID
	}
	online, err := OnlinePresences(ids, db)
	if err != nil {
		return nil, err
	}
	out := &MemberSidebar{Total: int64(len(members)), Online: int64(len(online)), Members: []*_db.CommunityMember{}, HoistedRoles: []_db.CommunityRole{}}
	for _, role := range roles {
		if role.Hoist {
			out.HoistedRoles = append(out.HoistedRoles, role)
		}
	}

	// O total de online é agregado; daqui em diante "online" é só o que quem pede pode saber.
	if viewerID == 0 {
		clear(online)
	} else {
		blocked, err := BlockedBetweenIDs(viewerID, db)
		if err != nil {
			return nil, err
		}
		for _, id := range blocked {
			delete(online, id)
		}
	}

	if channelID != 0 {
		var rolePerms []_db.CommunityChannelRolePerm
		if err := db.Where("community_channel_id = ?", channelID).Find(&rolePerms).Error; err != nil {
			return nil, err
		}
		var memberPerms []_db.CommunityChannelMemberPerm
		if err := db.Where("community_channel_id = ?", channelID).Find(&memberPerms).Error; err != nil {
			return nil, err
		}
		overrides := map[uint64][]_db.CommunityChannelMemberPerm{}
		for _, p := range memberPerms {
			overrides[p.ProfileID] = append(overrides[p.ProfileID], p)
		}
		members = slices.DeleteFunc(members, func(m _db.CommunityMember) bool {
			mine := append(slices.Clone(base), assigned[m.ProfileID]...)
			perms := resolveCommunityChannelPermissions(mine, rolePerms, overrides[m.ProfileID])
			return !ProfileHasPermissionCommunity(perms, db_enums.CommunityPermViewChannels)
		})
	}

	// Visitante não recebe o filtro por online (revelaria quem está conectado), só o corte no limite.
	out.OnlineOnly = viewerID != 0 && len(members) >= MemberSidebarLimit
	if out.OnlineOnly {
		members = slices.DeleteFunc(members, func(m _db.CommunityMember) bool { _, ok := online[m.ProfileID]; return !ok })
	}
	if len(members) > MemberSidebarLimit {
		members = members[:MemberSidebarLimit]
	}
	if len(members) == 0 {
		return out, nil
	}
	shown := make([]uint64, len(members))
	for i, m := range members {
		shown[i] = m.ProfileID
	}
	var profiles []_db.Profile
	if err := db.Where("id IN ?", shown).Find(&profiles).Error; err != nil {
		return nil, err
	}
	profileByID := map[uint64]*_db.Profile{}
	for i := range profiles {
		profileByID[profiles[i].ID] = &profiles[i]
	}
	for i := range members {
		m := &members[i]
		m.Profile = profileByID[m.ProfileID]
		mine := assigned[m.ProfileID]
		slices.SortFunc(mine, func(a, b _db.CommunityRole) int { return int(a.Position) - int(b.Position) })
		roleIDs := make([]string, len(mine))
		for j, role := range mine {
			roleIDs[j] = extra.ConvUint64ToString(role.ID)
		}
		m.RoleIDS = &roleIDs
		if m.Presence = online[m.ProfileID]; m.Presence == "" {
			m.Presence = PresenceOffline
		}
		out.Members = append(out.Members, m)
	}
	return out, nil
}
