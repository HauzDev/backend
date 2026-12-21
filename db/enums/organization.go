package db_enums

type OrganizationRolePerm uint64

// último usado: 1 << 17 (soma um para o próximo), alterar após alterar
const (
	OrganizationRolePermAdmin OrganizationRolePerm = 1 << 0 // Se concentra todas as permissões abaixo

	// Perfil da organização
	OrganizationRolePermProfileEdit         OrganizationRolePerm = 1 << 1 // Permite editar o perfil da organização
	OrganizationRolePermProfileEditUsername OrganizationRolePerm = 1 << 2 // Permite editar o username da organização

	// Postagens
	OrganizationRolePermPost       OrganizationRolePerm = 1 << 3 // Permite criar posts pelo perfil da organização
	OrganizationRolePermPostEdit   OrganizationRolePerm = 1 << 4 // Permite editar posts feitos pelo perfil da organização de autoria de outros membros da organização
	OrganizationRolePermPostDelete OrganizationRolePerm = 1 << 5 // Permite deletar posts feitos pelo perfil da organização de autoria de outros membros da organização
	OrganizationRolePermPostPins   OrganizationRolePerm = 1 << 6 // Permite fixar ou desfixar posts no perfil da organização
	OrganizationRolePermPostVote   OrganizationRolePerm = 1 << 7 // Permite dar upvote/downvote em postagens pelo perfil da organização

	// Votações
	OrganizationRolePermPollVote OrganizationRolePerm = 1 << 8 // Permite votar em votações pelo perfil da organização

	// Seguir
	OrganizationRolePermFollow  OrganizationRolePerm = 1 << 9  // Permite seguir ou deixar de seguir outros perfis pelo perfil da organização
	OrganizationRolePermFriends OrganizationRolePerm = 1 << 10 // Permite mandar, aceitar ou rejeitar pedidos de amizade pelo perfil da organização

	// Reconhecimento
	OrganizationRolePermAcknowledgments     OrganizationRolePerm = 1 << 11 // Permite aceitar/rejeitar mensagens de reconhecimento enviados no perfil da organização
	OrganizationRolePermAcknowledgmentsSend OrganizationRolePerm = 1 << 12 // Permite enviar mensagens de reconhecimento pelo perfil da organização
	OrganizationRolePermManageMembers       OrganizationRolePerm = 1 << 13
	OrganizationRolePermManageRoles         OrganizationRolePerm = 1 << 14
	OrganizationRolePermAuditLogView        OrganizationRolePerm = 1 << 15
	OrganizationRolePermManagePrivacy       OrganizationRolePerm = 1 << 16 // Permite alterar a privacidade do perfil da organização e quem envia/comenta reconhecimentos
	OrganizationRolePermResetAppTokens      OrganizationRolePerm = 1 << 18 // Permite resetar o token dos apps da organização
	OrganizationRolePermManageApps          OrganizationRolePerm = 1 << 17 // Permite criar e gerenciar os apps da organização (token, privacidade, whitelist)
)

// Permissões de moderação/gestão: nunca podem ir para o cargo protegido de membro.
const OrganizationModerationPerms = OrganizationRolePermAdmin | OrganizationRolePermProfileEdit |
	OrganizationRolePermProfileEditUsername | OrganizationRolePermPostEdit | OrganizationRolePermPostDelete |
	OrganizationRolePermPostPins | OrganizationRolePermManageMembers | OrganizationRolePermManageRoles |
	OrganizationRolePermAuditLogView | OrganizationRolePermManagePrivacy | OrganizationRolePermManageApps | OrganizationRolePermResetAppTokens

const (
	OrganizationRoleOwner  = 0
	OrganizationRoleMember = 255
)
