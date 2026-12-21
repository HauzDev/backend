package db_helpers

import (
	"reflect"
	"strings"
	"testing"

	db_enums "hauz.dev/api/db/enums"
	tables "hauz.dev/api/db/tables"
)

const (
	admin  = db_enums.CommunityPermAdmin
	post   = db_enums.CommunityPermPost
	view   = db_enums.CommunityPermViewChannels
	manage = db_enums.CommunityPermChannelsManage
)

func role(id uint64, pos uint8, perms db_enums.CommunityPerm) tables.CommunityRole {
	r := tables.CommunityRole{Position: pos, Permissions: perms}
	r.ID = id
	return r
}

func TestResolveChannelPermissions(t *testing.T) {
	mod, member := role(1, 10, post), role(2, 254, view)
	roles := []tables.CommunityRole{member, mod}
	over := func(id uint64, allow, deny db_enums.CommunityPerm) tables.CommunityChannelRolePerm {
		return tables.CommunityChannelRolePerm{CommunityRoleID: id, AllowedPerms: allow, DeniedPerms: deny}
	}
	mine := func(allow, deny db_enums.CommunityPerm) []tables.CommunityChannelMemberPerm {
		return []tables.CommunityChannelMemberPerm{{AllowedPerms: allow, DeniedPerms: deny}}
	}
	cases := []struct {
		name   string
		roles  []tables.CommunityRole
		byRole []tables.CommunityChannelRolePerm
		byUser []tables.CommunityChannelMemberPerm
		want   db_enums.CommunityPerm
	}{
		{"soma dos cargos", roles, nil, nil, post | view},
		{"negado no cargo", roles, []tables.CommunityChannelRolePerm{over(2, 0, view)}, nil, post},
		{"cargo mais alto vence", roles, []tables.CommunityChannelRolePerm{over(2, 0, post), over(1, post, 0)}, nil, post | view},
		{"cargo mais alto nega", roles, []tables.CommunityChannelRolePerm{over(2, post, 0), over(1, 0, post)}, nil, view},
		{"membro vence o cargo", roles, []tables.CommunityChannelRolePerm{over(1, 0, post)}, mine(post, 0), post | view},
		{"membro negado", roles, nil, mine(0, post), view},
		{"admin ignora sobrescritas", []tables.CommunityRole{role(3, 1, admin)}, []tables.CommunityChannelRolePerm{over(3, 0, admin|view)}, mine(0, view), admin},
		{"sobrescrita não concede admin", roles, []tables.CommunityChannelRolePerm{over(1, admin, 0)}, mine(admin, 0), post | view},
		{"mesma posição: menor ID vence", []tables.CommunityRole{role(9, 5, 0), role(8, 5, 0)},
			[]tables.CommunityChannelRolePerm{over(9, 0, post), over(8, post, 0)}, nil, post},
	}
	for _, c := range cases {
		if got := resolveCommunityChannelPermissions(c.roles, c.byRole, c.byUser); got != c.want {
			t.Errorf("%s: %d, esperado %d", c.name, got, c.want)
		}
	}
}

func TestFilterVisibleChannels(t *testing.T) {
	channel := func(id uint64, kind db_enums.CommunityChannelType, perms db_enums.CommunityPerm, parent uint64) *tables.CommunityChannel {
		ch := &tables.CommunityChannel{Type: kind, Permissions: perms}
		ch.ID = id
		if parent != 0 {
			ch.ParentID = &parent
		}
		return ch
	}
	forum, category := db_enums.CommunityChannelTypeForum, db_enums.CommunityChannelTypeCategory
	got := filterVisibleCommunityChannels([]*tables.CommunityChannel{
		channel(1, category, 0, 0), // tem filho visível
		channel(2, forum, view, 1),
		channel(3, forum, 0, 1),    // oculto
		channel(4, category, 0, 0), // só filhos ocultos
		channel(5, forum, post, 4),
		channel(6, category, manage, 0), // vazia, mas pode gerenciar
		channel(7, forum, admin, 0),
	})
	var ids []uint64
	for _, c := range got {
		ids = append(ids, c.ID)
	}
	want := []uint64{1, 2, 6, 7}
	if len(ids) != len(want) {
		t.Fatalf("%v", ids)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("%v", ids)
		}
	}
}

func TestPresetDefinitions(t *testing.T) {
	community := &tables.Community{Name: "x"}
	community.ID = 1
	guest, member := role(10, 255, 0), role(11, 254, 0)
	for preset, categories := range communityPresets {
		channels := buildPresetChannels(categories, community, "", &guest, &member)
		if len(channels) != len(categories) {
			t.Fatalf("%s: %d categorias", preset, len(channels))
		}
		for i, category := range channels {
			if category.Type != db_enums.CommunityChannelTypeCategory || len(category.Childs) != len(categories[i].forums) || len(category.RolePerms) != 2 {
				t.Errorf("%s/%s", preset, category.Name)
			}
			for _, p := range category.RolePerms {
				if categories[i].readOnly != (p.DeniedPerms&post != 0) || p.AllowedPerms&view == 0 || p.AllowedPerms&p.DeniedPerms != 0 {
					t.Errorf("%s/%s: permissões %d/%d", preset, category.Name, p.AllowedPerms, p.DeniedPerms)
				}
			}
		}
	}
	for preset, categories := range communityPresets {
		for _, category := range categories {
			for _, name := range append([]string{category.name}, category.forums...) {
				for _, language := range []string{"en", "es", "fr"} {
					if presetNames[name][language] == "" {
						t.Errorf("%s: %q sem tradução %s", preset, name, language)
					}
				}
			}
		}
	}
	if len(communityPresets) != 5 {
		t.Errorf("presets: %d", len(communityPresets))
	}
}

func TestNotificationAllowed(t *testing.T) {
	off := &tables.UserSettings{}
	on := &tables.UserSettings{NotifyFollows: true, NotifyFollowRequests: true, NotifyAcknowledgments: true, NotifyEventReminders: true, NotifyEventStarted: true, NotifyEventUpdates: true}
	for _, kind := range []db_enums.NotificationType{db_enums.NotificationFollow, db_enums.NotificationFollowRequest, db_enums.NotificationAcknowledgment, db_enums.NotificationEventReminder, db_enums.NotificationEventStarted, db_enums.NotificationEventUpdated} {
		if notificationAllowed(off, kind) || !notificationAllowed(on, kind) {
			t.Errorf("%s", kind)
		}
	}
	if !notificationAllowed(off, db_enums.NotificationModeration) {
		t.Error("avisos de moderação sempre chegam")
	}
}

// Cada toggle precisa ter a coluna "notify_"+Key e um tipo próprio.
func TestNotificationPreferences(t *testing.T) {
	settings := reflect.TypeOf(tables.UserSettings{})
	keys := map[string]bool{}
	for i := range settings.NumField() {
		if f := settings.Field(i); strings.HasPrefix(f.Name, "Notify") {
			keys[f.Tag.Get("json")] = true
		}
	}
	types := map[db_enums.NotificationType]bool{}
	for _, p := range NotificationPreferences {
		if !keys[p.Key] || types[p.Type] {
			t.Error("toggle sem coluna ou tipo repetido:", p.Key)
		}
		types[p.Type] = true
		delete(keys, p.Key)
	}
	if len(keys) > 0 {
		t.Error("colunas sem toggle:", keys)
	}
}
