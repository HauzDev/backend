package db_helpers

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"hauz.dev/api/extra"

	. "hauz.dev/api/db/enums"
	. "hauz.dev/api/db/tables"
)

func GetCommunityByID(id uint64, data *gorm.DB) (*Community, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var community Community
	err := db.Where("id = ?", id).First(&community).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &community, nil
}

func GetCommunityByName(name string, data *gorm.DB) (*Community, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var community Community
	err := db.Where("lc_name = ?", strings.TrimSpace(strings.ToLower(name))).First(&community).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &community, nil
}

func SearchCommunities(query string, limit int, data *gorm.DB) ([]Community, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	query = strings.TrimSpace(query)
	if query == "" || limit < 1 || limit > 50 {
		return nil, errors.New("Parâmetros de pesquisa inválidos")
	}
	var communities []Community
	// Curingas do LIKE digitados pelo usuário valem como texto.
	query = EscapeLike(query)
	err := db.Where("(lc_name LIKE ? OR description LIKE ?) AND (suspended_at IS NULL OR suspended_until <= now()) AND visibility <> ?", "%"+strings.ToLower(query)+"%", "%"+query+"%", CommunityVisibilityTypePrivate).Order("lc_name ASC").Limit(limit).Find(&communities).Error
	return communities, err
}

func GetProfileCommunities(profile *Profile, data *gorm.DB) (*[]Community, error) {
	db := getReadDB(data)
	if db == nil {
		return nil, errors.New("DB não disponível")
	}
	var communities []Community
	err := db.Joins("JOIN community_members ON community_members.community_id = communities.id").Where("community_members.profile_id = ? AND community_members.status IN ?", profile.ID, []CommunityMemberStatusType{CommunityMemberStatusTypeActive, CommunityMemberStatusTypePending}).Order("community_members.position ASC NULLS LAST, community_members.joined_at ASC, communities.id ASC").Find(&communities).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &communities, nil
}

func CreateCommunity(name string, owner *Profile, preset CommunityCreationPreset, language string, data *gorm.DB) (*Community, error) {
	if owner == nil || owner.ID == 0 || !extra.ValidateCommunityName(name) {
		return nil, errors.New("Algo está errado")
	}
	db := getWriteDB(data)
	if db == nil {
		return nil, errors.New("DB não Disponível")
	}
	if err := CheckCommunityLimit(owner.ID, db); err != nil {
		return nil, err
	}
	communityExists, err := GetCommunityByName(name, db)
	if err != nil {
		return nil, err
	}
	if communityExists != nil {
		return nil, errors.New("Já existe comunidade com esse nome.")
	}
	ownerRole := CommunityRole{
		Name:        "Dono",
		Position:    CommunityRoleOwner,
		Permissions: JoinCommunityPerms([]CommunityPerm{CommunityPermAdmin}),
	}
	// Membros e convidados veem os canais, postam e comentam; cada canal pode negar.
	memberPermissions := JoinCommunityPerms([]CommunityPerm{CommunityPermViewChannels, CommunityPermPost, CommunityPermComment})
	memberRole := CommunityRole{
		Name:        "Membro",
		Position:    CommunityRoleMember,
		Permissions: memberPermissions | CommunityPermShareExternal,
	}
	guestRole := CommunityRole{
		Name:        "Convidado",
		Position:    CommunityRoleGuest,
		Permissions: memberPermissions,
	}
	community := &Community{
		OwnerID:     owner.ID,
		Owner:       *owner,
		Name:        strings.TrimSpace(name),
		LcName:      strings.TrimSpace(strings.ToLower(name)),
		Description: "Não defini uma descrição alguma, posso fazer isso pelas configurações da comunidade!",
	}
	if err = db.Create(community).Error; err != nil {
		return nil, err
	}
	roles := []CommunityRole{ownerRole, memberRole, guestRole}
	for i := range roles {
		roles[i].CommunityID = community.ID
	}
	if err = db.Create(&roles).Error; err != nil {
		return nil, err
	}
	ownerRole, memberRole, guestRole = roles[0], roles[1], roles[2]
	community.Roles = roles

	member := CommunityMember{
		CommunityID: community.ID,
		ProfileID:   owner.ID,
		Status:      CommunityMemberStatusTypeActive,
	}
	if err = db.Create(&member).Error; err != nil {
		return nil, err
	}
	memberRoleLink := CommunityMemberRole{
		CommunityID:     community.ID,
		ProfileID:       owner.ID,
		CommunityRoleID: ownerRole.ID,
	}
	if err = db.Create(&memberRoleLink).Error; err != nil {
		return nil, err
	}
	member.Roles = []CommunityMemberRole{memberRoleLink}
	community.Members = []CommunityMember{member}

	return CreateCommunityDataByPreset(community, &guestRole, &memberRole, preset, language, data)
}

func CreateCommunityDataByPreset(community *Community, guest_role *CommunityRole, member_role *CommunityRole, preset CommunityCreationPreset, language string, data *gorm.DB) (*Community, error) {

	if community == nil || community.ID == 0 {
		return nil, errors.New("Comunidade inválida")
	}
	db := getWriteDB(data)
	if db == nil {
		return nil, errors.New("DB não Disponível")
	}
	categories, ok := communityPresets[preset]
	if !ok {
		return nil, errors.New("Preset inválido")
	}
	newChannels := buildPresetChannels(categories, community, language, guest_role, member_role)

	var head_admin_role = CommunityRole{
		CommunityID: community.ID,
		Community:   *community,
		Name:        "Administrador Principal",
		Position:    2,
		Permissions: CommunityPermAdmin,
	}
	var admin_role = CommunityRole{
		CommunityID: community.ID,
		Community:   *community,
		Name:        "Admin",
		Position:    15,
		Permissions: CommunityPermAdmin,
	}
	var mod_role = CommunityRole{
		CommunityID: community.ID,
		Community:   *community,
		Name:        "Moderador",
		Position:    27,
		Permissions: JoinCommunityPerms([]CommunityPerm{CommunityPermAuditView, CommunityPermPostDelete, CommunityPermPinPost, CommunityPermChannelsManage, CommunityPermManageEvents, CommunityPermManageMembers}),
	}
	var app_role = CommunityRole{
		CommunityID: community.ID,
		Community:   *community,
		Name:        "Aplicativos",
		Position:    40,
		Permissions: JoinCommunityPerms([]CommunityPerm{CommunityPermAuditView, CommunityPermPostDelete, CommunityPermPinPost, CommunityPermChannelsManage}),
	}
	newRoles := []CommunityRole{head_admin_role, admin_role, mod_role, app_role}

	community.Channels = newChannels
	community.Roles = newRoles
	err := db.Save(community).Error
	if err != nil {
		return nil, err
	}

	return community, err

}
