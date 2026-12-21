package db_tables_test

import (
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m, "tables", 4) }

func TestIDHooks(t *testing.T) {
	var a tables.TableID
	var b tables.HiddenTableID
	if a.BeforeCreate(nil) != nil || b.BeforeCreate(nil) != nil || a.ID == 0 || b.ID == 0 || a.ID == b.ID {
		t.Fatalf("%d %d", a.ID, b.ID)
	}
	a.ID = 5
	b.ID = 6
	a.BeforeCreate(nil)
	b.BeforeCreate(nil)
	if a.ID != 5 || b.ID != 6 {
		t.Fatal("ID informado não pode mudar")
	}
}

func TestCommunityHooks(t *testing.T) {
	c := tables.Community{Name: "GoLang"}
	c.BeforeCreate(nil)
	if c.ID == 0 || c.LcName != "golang" || c.Visibility != db_enums.CommunityVisibilityTypePublic {
		t.Fatalf("%+v", c)
	}
	c = tables.Community{Name: "X", LcName: "mantido", Visibility: db_enums.CommunityVisibilityTypePrivate}
	c.ID = 3
	c.BeforeCreate(nil)
	if c.ID != 3 || c.LcName != "mantido" || c.Visibility != db_enums.CommunityVisibilityTypePrivate {
		t.Fatalf("%+v", c)
	}
}

func TestMemberChannelHistoryHooks(t *testing.T) {
	var m tables.CommunityMember
	m.BeforeCreate(nil)
	if m.JoinedAt.IsZero() {
		t.Error("JoinedAt")
	}
	when := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	m.JoinedAt = when
	m.BeforeCreate(nil)
	if !m.JoinedAt.Equal(when) {
		t.Error("JoinedAt informado mudou")
	}

	var ch tables.CommunityChannel
	ch.BeforeCreate(nil)
	if ch.ID == 0 || ch.Position <= ch.ID {
		t.Errorf("canal %d %d", ch.ID, ch.Position)
	}

	var h tables.ProfilePostHistory
	h.BeforeCreate(nil)
	if time.Since(h.At) > time.Second {
		t.Error("At")
	}
}

func TestAfterFindCounts(t *testing.T) {
	conn := testenv.DB(t)
	author := testenv.NewAccount(t, conn, "autora")
	voter := testenv.NewAccount(t, conn, "votante")
	poll := testenv.NewPost(t, conn, author, "", testenv.WithPoll(time.Hour))
	option := poll.Fragments[0].Options[0]
	if err := conn.Omit("Fragment", "Profile", "Option").Create(&tables.PollVote{FragmentID: poll.Fragments[0].ID, ProfileID: voter.Profile.ID, OptionID: option.ID}).Error; err != nil {
		t.Fatal(err)
	}
	var options []tables.PollOption
	if err := conn.Order("option").Find(&options).Error; err != nil {
		t.Fatal(err)
	}
	if len(options) != 2 || *options[0].Votes != 1 || *options[1].Votes != 0 {
		t.Fatalf("contagem de votos: %+v", options)
	}

	event := testenv.NewPost(t, conn, author, "", testenv.WithEvent(time.Hour))
	if err := conn.Omit("Fragment", "Profile").Create(&tables.EventAttendee{FragmentID: event.Fragments[0].ID, ProfileID: voter.Profile.ID}).Error; err != nil {
		t.Fatal(err)
	}
	var fragment tables.PostFragment
	conn.First(&fragment, "id = ?", event.Fragments[0].ID)
	if fragment.Attendees == nil || *fragment.Attendees != 1 {
		t.Fatal("inscritos")
	}
	var text tables.PostFragment
	conn.First(&text, "id = ?", testenv.NewPost(t, conn, author, "oi").Fragments[0].ID)
	if text.Attendees != nil {
		t.Fatal("só eventos têm inscritos")
	}
}
