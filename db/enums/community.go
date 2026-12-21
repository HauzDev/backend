package db_enums

type CommunityPerm uint64

// último usado: 1 << 14 (soma um para o próximo), alterar após alterar
const (
	CommunityPermAdmin CommunityPerm = 1 << 0 // Se concentra todas as permissões abaixo

	// Conteúdo da comunidade
	CommunityPermPost       CommunityPerm = 1 << 1 // Permite criar postagens na comunidade
	CommunityPermComment    CommunityPerm = 1 << 2 // Permite comentar em postagens da comunidade
	CommunityPermViewPost   CommunityPerm = 1 << 3 // Permite visualizar postagens da comunidade
	CommunityPermPostDelete CommunityPerm = 1 << 4 // Permite deletar postagens de outros membros da comunidade
	CommunityPermPinPost    CommunityPerm = 1 << 5 // Permite fixar ou desfixar postagens de canais da comunidade

	// Perfil da comunidade
	CommunityPermManage CommunityPerm = 1 << 6 // Permite modificar a comunidade

	// Cargos e membros
	CommunityPermManageRoles CommunityPerm = 1 << 7 // Permite criar, editar, remover e dar cargos da comunidade

	// Canais
	CommunityPermViewChannels   CommunityPerm = 1 << 8 // Permite criar, editar e remover canais da comunidade
	CommunityPermChannelsManage CommunityPerm = 1 << 9 // Permite criar, editar e remover canais da comunidade

	// Auditoria
	CommunityPermAuditView     CommunityPerm = 1 << 10 // Permite visualizar os registros de auditoria da comunidade
	CommunityPermManageMembers CommunityPerm = 1 << 11 // Permite banir, expulsar e mutar membros

	// Eventos
	CommunityPermManageEvents CommunityPerm = 1 << 12 // Permite criar, editar e apagar eventos da comunidade

	// Compartilhamento
	CommunityPermShareExternal CommunityPerm = 1 << 13 // Permite repostar e citar, nesta comunidade, postagens de outras comunidades

	// Apps
	CommunityPermManageApps CommunityPerm = 1 << 14 // Permite instalar e remover apps da comunidade
)

// Permissões de moderação/gestão: nunca podem ir para os cargos protegidos (membro e convidado).
const CommunityModerationPerms = CommunityPermAdmin | CommunityPermPostDelete | CommunityPermPinPost |
	CommunityPermManage | CommunityPermManageRoles | CommunityPermChannelsManage | CommunityPermAuditView |
	CommunityPermManageMembers | CommunityPermManageEvents | CommunityPermManageApps

const CommunityRoleOwner = 0
const CommunityRoleMember = 254
const CommunityRoleGuest = 255

type CommunityCreationPreset string

const (
	CommunityCreationPresetBasic      CommunityCreationPreset = "BASIC"
	CommunityCreationPresetOpenSource CommunityCreationPreset = "OPEN_SOURCE"
	CommunityCreationPresetStudy      CommunityCreationPreset = "STUDY"
	CommunityCreationPresetProduct    CommunityCreationPreset = "PRODUCT"
	CommunityCreationPresetGameDev    CommunityCreationPreset = "GAMEDEV"
)

type CommunityMemberStatusType string

const (
	CommunityMemberStatusTypeActive  CommunityMemberStatusType = "Active"
	CommunityMemberStatusTypePending CommunityMemberStatusType = "PENDING"
	CommunityMemberStatusTypeLeft    CommunityMemberStatusType = "LEFT"
	CommunityMemberStatusTypeBanned  CommunityMemberStatusType = "BANNED"
)

type CommunityChannelType uint8

const (
	CommunityChannelTypeForum    CommunityChannelType = 1
	CommunityChannelTypeCategory CommunityChannelType = 2
	CommunityChannelTypeLink     CommunityChannelType = 3 // sem postagens: clicar abre a URL
)

type CommunityVisibilityType string

const (
	CommunityVisibilityTypePublic  CommunityVisibilityType = "PUBLIC"
	CommunityVisibilityTypeAuthed  CommunityVisibilityType = "AUTHED"
	CommunityVisibilityTypePrivate CommunityVisibilityType = "PRIVATE"
)

func JoinCommunityPerms(perms []CommunityPerm) CommunityPerm {
	var combinedPerms CommunityPerm = 0
	for _, perm := range perms {
		combinedPerms |= perm
	}
	return combinedPerms
}
