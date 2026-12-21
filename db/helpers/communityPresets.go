package db_helpers

import (
	. "hauz.dev/api/db/enums"
	. "hauz.dev/api/db/tables"
)

type presetCategory struct {
	name     string
	readOnly bool // membros e convidados só visualizam
	forums   []string
}

var presetInfoCategory = presetCategory{name: "Informações", readOnly: true, forums: []string{"boas-vindas", "informações", "anúncios"}}

// Canais criados por cada preset, na ordem em que aparecem.
var communityPresets = map[CommunityCreationPreset][]presetCategory{
	CommunityCreationPresetBasic: {
		presetInfoCategory,
		{name: "Conversas", forums: []string{"geral", "sugestões", "off-topic"}},
	},
	// Biblioteca ou ferramenta de código aberto.
	CommunityCreationPresetOpenSource: {
		{name: "Informações", readOnly: true, forums: []string{"boas-vindas", "como-contribuir", "anúncios", "releases"}},
		{name: "Conversas", forums: []string{"geral", "off-topic"}},
		{name: "Projeto", forums: []string{"ajuda", "bugs", "ideias", "pull-requests", "roadmap"}},
	},
	// Aprendizado de programação.
	CommunityCreationPresetStudy: {
		presetInfoCategory,
		{name: "Conversas", forums: []string{"geral", "apresentações", "off-topic"}},
		{name: "Estudos", forums: []string{"dúvidas", "code-review", "desafios", "materiais"}},
		{name: "Carreira", forums: []string{"vagas", "currículo-e-portfólio", "entrevistas"}},
	},
	// Produto, SaaS ou app e seus usuários.
	CommunityCreationPresetProduct: {
		{name: "Informações", readOnly: true, forums: []string{"boas-vindas", "anúncios", "changelog"}},
		{name: "Conversas", forums: []string{"geral", "off-topic"}},
		{name: "Suporte", forums: []string{"ajuda", "bugs"}},
		{name: "Produto", forums: []string{"feedback", "sugestões", "mostre-o-que-fez"}},
	},
	CommunityCreationPresetGameDev: {
		presetInfoCategory,
		{name: "Conversas", forums: []string{"geral", "off-topic"}},
		{name: "Desenvolvimento", forums: []string{"programação", "arte-e-áudio", "game-design", "dúvidas"}},
		{name: "Projetos", forums: []string{"devlogs", "playtests", "procurando-equipe", "game-jams"}},
	},
}

func buildPresetChannels(categories []presetCategory, community *Community, language string, roles ...*CommunityRole) []CommunityChannel {
	channels := make([]CommunityChannel, 0, len(categories))
	for _, category := range categories {
		allowed := JoinCommunityPerms([]CommunityPerm{CommunityPermPost, CommunityPermComment, CommunityPermViewChannels, CommunityPermShareExternal})
		var denied CommunityPerm
		if category.readOnly {
			allowed = CommunityPermViewChannels
			denied = JoinCommunityPerms([]CommunityPerm{CommunityPermPost, CommunityPermComment, CommunityPermShareExternal})
		}
		// Cada canal precisa da própria slice, pois o gorm grava o ID do canal nela.
		rolePerms := func() []CommunityChannelRolePerm {
			perms := make([]CommunityChannelRolePerm, 0, len(roles))
			for _, role := range roles {
				perms = append(perms, CommunityChannelRolePerm{
					CommunityRoleID: role.ID,
					CommunityRole:   *role,
					AllowedPerms:    allowed,
					DeniedPerms:     denied,
				})
			}
			return perms
		}
		newChannel := func(channelType CommunityChannelType, name string) CommunityChannel {
			return CommunityChannel{
				Type:        channelType,
				Name:        name,
				CommunityID: community.ID,
				Community:   *community,
				RolePerms:   rolePerms(),
			}
		}
		parent := newChannel(CommunityChannelTypeCategory, presetName(category.name, language))
		for _, name := range category.forums {
			parent.Childs = append(parent.Childs, newChannel(CommunityChannelTypeForum, presetName(name, language)))
		}
		channels = append(channels, parent)
	}
	return channels
}
