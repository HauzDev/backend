package db_enums

import "testing"

func TestJoinCommunityPerms(t *testing.T) {
	if JoinCommunityPerms(nil) != 0 {
		t.Error("vazio")
	}
	got := JoinCommunityPerms([]CommunityPerm{CommunityPermPost, CommunityPermComment, CommunityPermPost})
	if got != CommunityPermPost|CommunityPermComment {
		t.Errorf("%d", got)
	}
}

// Cada permissão precisa ser um bit único.
func TestPermissionBitsAreUnique(t *testing.T) {
	community := []CommunityPerm{CommunityPermAdmin, CommunityPermPost, CommunityPermComment, CommunityPermViewPost, CommunityPermPostDelete, CommunityPermPinPost, CommunityPermManage, CommunityPermManageRoles, CommunityPermViewChannels, CommunityPermChannelsManage, CommunityPermAuditView, CommunityPermManageMembers, CommunityPermManageEvents, CommunityPermShareExternal}
	var seen uint64
	for _, p := range community {
		if p == 0 || p&(p-1) != 0 || seen&uint64(p) != 0 {
			t.Errorf("permissão de comunidade repetida: %d", p)
		}
		seen |= uint64(p)
	}
	org := []OrganizationRolePerm{OrganizationRolePermAdmin, OrganizationRolePermProfileEdit, OrganizationRolePermProfileEditUsername, OrganizationRolePermPost, OrganizationRolePermPostEdit, OrganizationRolePermPostDelete, OrganizationRolePermPostPins, OrganizationRolePermPostVote, OrganizationRolePermPollVote, OrganizationRolePermFollow, OrganizationRolePermFriends, OrganizationRolePermAcknowledgments, OrganizationRolePermAcknowledgmentsSend, OrganizationRolePermManageMembers, OrganizationRolePermManageRoles, OrganizationRolePermAuditLogView}
	seen = 0
	for _, p := range org {
		if p == 0 || p&(p-1) != 0 || seen&uint64(p) != 0 {
			t.Errorf("permissão de organização repetida: %d", p)
		}
		seen |= uint64(p)
	}
}

func TestReportReasonValid(t *testing.T) {
	for _, r := range []ReportReason{ReportReasonSpam, ReportReasonHarassment, ReportReasonHate, ReportReasonSexual, ReportReasonViolence, ReportReasonIllegal, ReportReasonImpersonation, ReportReasonOther} {
		if !r.Valid() {
			t.Errorf("%s", r)
		}
	}
	for _, r := range []ReportReason{"", "spam", "X"} {
		if r.Valid() {
			t.Errorf("%q aceito", r)
		}
	}
}

func TestProfileAudienceValid(t *testing.T) {
	for _, a := range []ProfileAudience{ProfileAudienceEveryone, ProfileAudienceFollowers, ProfileAudienceFriends, ProfileAudienceBestFriends, ProfileAudienceNobody} {
		if !a.Valid() {
			t.Errorf("%s", a)
		}
	}
	for _, a := range []ProfileAudience{"", "friends", "ALL"} {
		if a.Valid() {
			t.Errorf("%q aceito", a)
		}
	}
}
