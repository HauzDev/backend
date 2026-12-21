package routes_test

import (
	"testing"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestMoveChannel(t *testing.T) {
	e := setup(t)
	a := testenv.NewAccount(t, e.db, "ana")
	b := testenv.NewAccount(t, e.db, "bia")
	c := testenv.NewCommunity(t, e.db, a, "sala", db_enums.CommunityVisibilityTypePublic)
	e.ok(e.db.Exec("DELETE FROM community_channels WHERE community_id = ?", c.ID).Error)
	add := func(name string, kind db_enums.CommunityChannelType) tables.CommunityChannel {
		ch := tables.CommunityChannel{CommunityID: c.ID, Name: name, Type: kind}
		e.ok(e.db.Create(&ch).Error)
		return ch
	}
	one := add("um", db_enums.CommunityChannelTypeForum)
	two := add("dois", db_enums.CommunityChannelTypeForum)
	cat := add("cat", db_enums.CommunityChannelTypeCategory)

	url := "/communities/sala/channels"
	check := func(parent *uint64, names ...string) {
		t.Helper()
		var list []tables.CommunityChannel
		e.ok(e.db.Where("community_id = ?", c.ID).Order("position").Find(&list).Error)
		for i, ch := range list {
			if ch.Name != names[i] {
				t.Fatalf("posição %d: %q, queria %q", i, ch.Name, names[i])
			}
			if ch.ID == one.ID && (ch.ParentID == nil) != (parent == nil) {
				t.Fatalf("parent_id: %v", ch.ParentID)
			}
		}
	}

	e.want(204, 0, "PATCH", url, a.Token, M{"channel_id": two.ID, "before_id": one.ID})
	check(nil, "dois", "um", "cat")
	e.want(204, 0, "PATCH", url, a.Token, M{"channel_id": two.ID, "after_id": one.ID})
	check(nil, "um", "dois", "cat")
	e.want(204, 0, "PATCH", url, a.Token, M{"channel_id": one.ID, "parent_id": cat.ID})
	check(&cat.ID, "dois", "cat", "um")
	e.want(204, 0, "PATCH", url, a.Token, M{"channel_id": one.ID, "root": true})
	check(nil, "dois", "cat", "um")

	e.want(400, 5, "PATCH", url, a.Token, M{"channel_id": one.ID})
	e.want(400, 5, "PATCH", url, a.Token, M{"channel_id": one.ID, "before_id": cat.ID})
	e.want(400, 5, "PATCH", url, a.Token, M{"channel_id": cat.ID, "root": true})
	e.want(400, 5, "PATCH", url, a.Token, M{"channel_id": one.ID, "parent_id": two.ID})
	e.want(403, 14, "PATCH", url, b.Token, M{"channel_id": one.ID, "before_id": two.ID})
}
