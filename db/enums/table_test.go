package db_enums

import "testing"

func TestVerificationValidFor(t *testing.T) {
	cases := []struct {
		v    VerificationType
		org  bool
		want bool
	}{
		{VerificationUser, false, true}, {VerificationUser, true, false},
		{VerificationOrganization, true, true}, {VerificationOrganization, false, false},
		{VerificationPlatformOfficial, true, true}, {VerificationPlatformOfficial, false, false},
		{VerificationImportantTech, true, true}, {VerificationImportantTech, false, false},
		{VerificationGovernment, true, true}, {VerificationGovernment, false, false},
		{VerificationNone, true, false}, {VerificationNone, false, false},
		{"user", false, false}, {"OUTRO", true, false},
	}
	for _, c := range cases {
		if got := c.v.ValidFor(c.org); got != c.want {
			t.Errorf("%q.ValidFor(%v) = %v", c.v, c.org, got)
		}
	}
}

func TestRequestStatusValid(t *testing.T) {
	for _, s := range []RequestStatus{RequestStatusPending, RequestStatusApproved, RequestStatusRejected} {
		if !s.Valid() {
			t.Errorf("%q recusado", s)
		}
	}
	for _, s := range []RequestStatus{"", "pending", "DONE", " PENDING"} {
		if s.Valid() {
			t.Errorf("%q aceito", s)
		}
	}
}

func TestJoinCommunityPermsTable(t *testing.T) {
	cases := []struct {
		in   []CommunityPerm
		want CommunityPerm
	}{
		{[]CommunityPerm{}, 0},
		{[]CommunityPerm{CommunityPermAdmin}, CommunityPermAdmin},
		{[]CommunityPerm{CommunityPermPost, CommunityPermPost}, CommunityPermPost},
		{[]CommunityPerm{CommunityPermPost, CommunityPermComment, CommunityPermViewPost}, CommunityPermPost | CommunityPermComment | CommunityPermViewPost},
		{[]CommunityPerm{0, 0}, 0},
		{[]CommunityPerm{CommunityPermManage, 0}, CommunityPermManage},
	}
	for i, c := range cases {
		if got := JoinCommunityPerms(c.in); got != c.want {
			t.Errorf("caso %d: %d != %d", i, got, c.want)
		}
	}
}

func TestPermsDoNotOverlapWhenJoined(t *testing.T) {
	perms := []CommunityPerm{CommunityPermPost, CommunityPermComment, CommunityPermViewPost, CommunityPermManage, CommunityPermAuditView}
	joined := JoinCommunityPerms(perms)
	for _, p := range perms {
		if joined&p != p {
			t.Errorf("perm %d perdida", p)
		}
		without := JoinCommunityPerms(append([]CommunityPerm{}, perms...)) &^ p
		if without&p != 0 {
			t.Errorf("perm %d não removível", p)
		}
	}
}

func TestReportReasonRejectsLowercase(t *testing.T) {
	for _, r := range []ReportReason{"spam", "hate", "other", " SPAM"} {
		if r.Valid() {
			t.Errorf("%q aceito", r)
		}
	}
}
