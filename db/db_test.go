package db_test

import (
	"testing"

	"hauz.dev/api/db"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m, "db", 5) }

func TestGetDBMigratesEveryTable(t *testing.T) {
	conn := testenv.DB(t)
	if db.GetDB() != conn || db.GetReadDB() != conn || db.GetWriteDB() != conn {
		t.Fatal("a conexão precisa ser única")
	}
	for _, model := range []any{
		&tables.Profile{}, &tables.User{}, &tables.Invite{}, &tables.Passkey{}, &tables.Session{}, &tables.UserOAuth{},
		&tables.ProfileFollow{}, &tables.Acknowledgment{}, &tables.GithubIntegration{}, &tables.UserPunishment{}, &tables.UserSettings{},
		&tables.AcknowledgmentComment{}, &tables.Notification{}, &tables.Community{}, &tables.CommunityRole{}, &tables.CommunityMember{},
		&tables.CommunityMemberRole{}, &tables.CommunityChannel{}, &tables.CommunityChannelRolePerm{}, &tables.CommunityChannelMemberPerm{},
		&tables.CommunityAuditLog{}, &tables.Organization{}, &tables.OrganizationRole{}, &tables.OrganizationMember{},
		&tables.OrganizationMemberRole{}, &tables.OrganizationAuditLog{}, &tables.Post{}, &tables.PostFragment{}, &tables.PostLike{},
		&tables.ProfilePostHistory{}, &tables.PollOption{}, &tables.PollVote{}, &tables.EventAttendee{}, &tables.Report{},
		&tables.PlatformAuditLog{}, &tables.ProfileBlock{}, &tables.OrganizationMemberCommunity{}, &tables.OrganizationAccessPolicy{}, &tables.OrganizationAccessEntry{},
	} {
		if !conn.Migrator().HasTable(model) {
			t.Errorf("tabela ausente para %T", model)
		}
	}
}

func TestRunAllRawIsIdempotent(t *testing.T) {
	conn := testenv.DB(t)
	for range 2 {
		if err := db.RunAllRaw(conn); err != nil {
			t.Fatal(err)
		}
	}
	var n int64
	if err := conn.Raw("SELECT count(*) FROM pg_proc WHERE proname = 'get_feed'").Scan(&n).Error; err != nil || n != 0 {
		t.Fatalf("get_feed: %d %v", n, err)
	}
}
