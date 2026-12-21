package db_enums

// Ações da auditoria das comunidades (CommunityAuditLog.ActionFlag). 1 a 10 ficam em routes/communities/name/mod.
const (
	CommunityAuditRoleCreated          uint64 = 11
	CommunityAuditRoleUpdated          uint64 = 12
	CommunityAuditRoleDeleted          uint64 = 13
	CommunityAuditMemberRoleAdded      uint64 = 14
	CommunityAuditMemberRoleRemoved    uint64 = 15
	CommunityAuditChannelCreated       uint64 = 16
	CommunityAuditChannelUpdated       uint64 = 17
	CommunityAuditChannelDeleted       uint64 = 18
	CommunityAuditChannelPermissions   uint64 = 19
	CommunityAuditEventDeleted         uint64 = 20 // evento de outra pessoa
	CommunityAuditEventUpdated         uint64 = 21 // evento de outra pessoa
	CommunityAuditUpdated              uint64 = 22 // nome, descrição ou visibilidade
	CommunityAuditOwnershipTransferred uint64 = 23 // o cargo de dono passou para outro membro
)

// Ações da auditoria das organizações (OrganizationAuditLog.ActionFlag).
const (
	OrganizationAuditCreated            uint64 = 1
	OrganizationAuditMemberInvited      uint64 = 2
	OrganizationAuditMemberRemoved      uint64 = 3
	OrganizationAuditMemberJoined       uint64 = 4 // aceitou o convite
	OrganizationAuditCommunitiesAccess  uint64 = 5
	OrganizationAuditRoleCreated        uint64 = 6
	OrganizationAuditRoleUpdated        uint64 = 7
	OrganizationAuditMemberRoleAdded    uint64 = 8
	OrganizationAuditMemberRoleRemoved  uint64 = 9
	OrganizationAuditProfileUpdated     uint64 = 10
	OrganizationAuditUsernameChanged    uint64 = 11
	OrganizationAuditPostEdited         uint64 = 12 // postagem feita por outro membro
	OrganizationAuditAccessChanged      uint64 = 13 // allow/block list de comunidades e canais
	OrganizationAuditAffiliationChanged uint64 = 14
	OrganizationAuditAppCreated         uint64 = 15
	OrganizationAuditAppUpdated         uint64 = 16
	OrganizationAuditAppTokenReset      uint64 = 17
	OrganizationAuditAppDeleted         uint64 = 18
)

// CommunityAuditActions dá o nome de cada ActionFlag das comunidades.
var CommunityAuditActions = map[uint64]string{
	1: "post_hidden", 2: "user_banned", 3: "user_unbanned", 4: "user_kicked", 5: "user_muted",
	6: "user_unmuted", 7: "post_restored", 8: "request_approved", 9: "request_rejected", 10: "report_handled",
	CommunityAuditRoleCreated:          "role_created",
	CommunityAuditRoleUpdated:          "role_updated",
	CommunityAuditRoleDeleted:          "role_deleted",
	CommunityAuditMemberRoleAdded:      "member_role_added",
	CommunityAuditMemberRoleRemoved:    "member_role_removed",
	CommunityAuditChannelCreated:       "channel_created",
	CommunityAuditChannelUpdated:       "channel_updated",
	CommunityAuditChannelDeleted:       "channel_deleted",
	CommunityAuditChannelPermissions:   "channel_permissions_changed",
	CommunityAuditEventDeleted:         "event_deleted",
	CommunityAuditEventUpdated:         "event_updated",
	CommunityAuditUpdated:              "community_updated",
	CommunityAuditOwnershipTransferred: "ownership_transferred",
}

// OrganizationAuditActions é o mesmo para organizações.
var OrganizationAuditActions = map[uint64]string{
	OrganizationAuditCreated:            "organization_created",
	OrganizationAuditMemberInvited:      "member_invited",
	OrganizationAuditMemberRemoved:      "member_removed",
	OrganizationAuditMemberJoined:       "member_joined",
	OrganizationAuditCommunitiesAccess:  "communities_access_changed",
	OrganizationAuditRoleCreated:        "role_created",
	OrganizationAuditRoleUpdated:        "role_updated",
	OrganizationAuditMemberRoleAdded:    "member_role_added",
	OrganizationAuditMemberRoleRemoved:  "member_role_removed",
	OrganizationAuditProfileUpdated:     "profile_updated",
	OrganizationAuditUsernameChanged:    "username_changed",
	OrganizationAuditPostEdited:         "post_edited",
	OrganizationAuditAccessChanged:      "access_changed",
	OrganizationAuditAffiliationChanged: "affiliation_changed",
	OrganizationAuditAppCreated:         "app_created",
	OrganizationAuditAppUpdated:         "app_updated",
	OrganizationAuditAppTokenReset:      "app_token_reset",
	OrganizationAuditAppDeleted:         "app_deleted",
}
