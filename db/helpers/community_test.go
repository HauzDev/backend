package db_helpers_test

import (
	"testing"
	"time"

	db_enums "hauz.dev/api/db/enums"
	h "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestCreateCommunityPresets(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")
	for preset, forums := range map[db_enums.CommunityCreationPreset]int64{"BASIC": 6, "OPEN_SOURCE": 11, "STUDY": 13, "PRODUCT": 10, "GAMEDEV": 13} {
		c, err := h.CreateCommunity("c"+string(preset[:2]), &a.Profile, preset, "", conn)
		ok(t, err)
		if c.OwnerID != a.Profile.ID || c.Visibility != db_enums.CommunityVisibilityTypePublic {
			t.Fatalf("%+v", c)
		}
		if n := count(t, conn, &tables.CommunityChannel{}, "community_id = ? AND type = ?", c.ID, db_enums.CommunityChannelTypeForum); n != forums {
			t.Errorf("%s: %d fóruns, esperado %d", preset, n, forums)
		}
		if n := count(t, conn, &tables.CommunityRole{}, "community_id = ?", c.ID); n != 7 {
			t.Errorf("%s: %d cargos", preset, n)
		}
		if n := count(t, conn, &tables.CommunityMemberRole{}, "community_id = ? AND profile_id = ?", c.ID, a.Profile.ID); n != 1 {
			t.Errorf("%s: o dono precisa do cargo", preset)
		}
		// Cada canal filho aponta para a categoria e tem as sobrescritas de convidado e membro.
		if n := count(t, conn, &tables.CommunityChannel{}, "community_id = ? AND type = ? AND parent_id IS NULL", c.ID, db_enums.CommunityChannelTypeForum); n != 0 {
			t.Errorf("%s: %d fóruns sem categoria", preset, n)
		}
	}
	for name, args := range map[string]struct {
		name  string
		owner *tables.Profile
	}{
		"nome repetido": {"CBA", &a.Profile}, "nome inválido": {"a b", &a.Profile}, "sem dono": {"livre", nil}, "dono sem id": {"livre", &tables.Profile{}},
	} {
		if _, err := h.CreateCommunity(args.name, args.owner, "BASIC", "", conn); err == nil {
			t.Error(name)
		}
	}
	if _, err := h.CreateCommunityDataByPreset(nil, nil, nil, "BASIC", "", conn); err == nil {
		t.Error("comunidade nula")
	}
	c := testenv.NewCommunity(t, conn, a, "outra", "")
	if _, err := h.CreateCommunityDataByPreset(c, nil, nil, "NADA", "", conn); err == nil {
		t.Error("preset inválido")
	}
}

func TestCreateCommunityLanguage(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")
	c, err := h.CreateCommunity("english", &a.Profile, "BASIC", "en", conn)
	ok(t, err)
	for _, name := range []string{"Information", "welcome", "Chat", "general"} {
		if n := count(t, conn, &tables.CommunityChannel{}, "community_id = ? AND name = ?", c.ID, name); n != 1 {
			t.Errorf("canal %q: %d", name, n)
		}
	}
}

func TestCommunityLookupAndSearch(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")
	c := testenv.NewCommunity(t, conn, a, "GoLang", "")
	testenv.NewCommunity(t, conn, a, "Rust", "")

	if got := must(h.GetCommunityByID(c.ID, conn)); got.Name != "GoLang" {
		t.Error("por id")
	}
	if got := must(h.GetCommunityByName("  GOLANG ", conn)); got == nil || got.ID != c.ID {
		t.Error("por nome")
	}
	if must(h.GetCommunityByID(1, conn)) != nil || must(h.GetCommunityByName("nada", conn)) != nil {
		t.Error("inexistente deve ser nil")
	}
	if got := must(h.SearchCommunities(" gOl ", 10, conn)); len(got) != 1 || got[0].ID != c.ID {
		t.Errorf("busca: %+v", got)
	}
	if got := must(h.SearchCommunities("descrição", 10, conn)); len(got) != 2 || got[0].Name != "GoLang" {
		t.Errorf("busca pela descrição, ordenada: %+v", got)
	}
	if got := must(h.SearchCommunities("descrição", 1, conn)); len(got) != 1 {
		t.Error("limite")
	}
	for _, bad := range []struct {
		q string
		n int
	}{{"", 10}, {"  ", 10}, {"go", 0}, {"go", 51}} {
		if _, err := h.SearchCommunities(bad.q, bad.n, conn); err == nil {
			t.Errorf("%+v", bad)
		}
	}
}

func TestMembership(t *testing.T) {
	conn := testenv.DB(t)
	owner := testenv.NewAccount(t, conn, "dona")
	m := testenv.NewAccount(t, conn, "membro")
	public := testenv.NewCommunity(t, conn, owner, "publica", "")
	private := testenv.NewCommunity(t, conn, owner, "privada", db_enums.CommunityVisibilityTypePrivate)
	authed := testenv.NewCommunity(t, conn, owner, "logados", db_enums.CommunityVisibilityTypeAuthed)

	member := func(c *tables.Community) *tables.CommunityMember {
		return must(h.GetCommunityMemberByProfile(c, &m.Profile, conn))
	}
	access := func(c *tables.Community, p *tables.Profile) bool {
		return must(h.CanProfileAccessCommunityMetadata(c, p, conn))
	}
	if member(public) != nil || must(h.DoesProfileAreCommunityMember(public, &m.Profile, conn)) {
		t.Fatal("ainda não é membro")
	}
	if !access(public, nil) || access(private, nil) || access(authed, nil) || !access(authed, &m.Profile) || access(private, &m.Profile) {
		t.Fatal("acesso por visibilidade")
	}

	ok(t, h.JoinCommunity(public, &m.Profile, conn))
	ok(t, h.JoinCommunity(public, &m.Profile, conn)) // repetir não muda nada
	ok(t, h.JoinCommunity(private, &m.Profile, conn))
	if member(public).Status != db_enums.CommunityMemberStatusTypeActive || member(private).Status != db_enums.CommunityMemberStatusTypePending {
		t.Fatal("status ao entrar")
	}
	if access(private, &m.Profile) {
		t.Error("pedido pendente não dá acesso")
	}
	if !must(h.DoesProfileAreCommunityMember(public, &m.Profile, conn)) {
		t.Error("é membro")
	}
	if got := must(h.GetProfileCommunities(&m.Profile, conn)); len(*got) != 2 {
		t.Errorf("comunidades do perfil: %d", len(*got))
	}
	if got := must(h.ListCommunityMembers(public, 0, 20, conn)); len(got) != 2 || got[0].Profile == nil || got[0].RoleIDS == nil {
		t.Errorf("membros: %+v", got)
	}

	ok(t, h.LeaveCommunity(public, &m.Profile, conn))
	if member(public).Status != db_enums.CommunityMemberStatusTypeLeft {
		t.Error("saiu")
	}
	if got := must(h.GetProfileCommunities(&m.Profile, conn)); len(*got) != 1 {
		t.Errorf("depois de sair: %d", len(*got))
	}
	ok(t, h.JoinCommunity(public, &m.Profile, conn))
	if member(public).Status != db_enums.CommunityMemberStatusTypeActive {
		t.Error("voltou")
	}

	ban := func(until time.Time) {
		ok(t, conn.Model(&tables.CommunityMember{}).Where("community_id = ? AND profile_id = ?", public.ID, m.Profile.ID).
			Updates(map[string]any{"status": db_enums.CommunityMemberStatusTypeBanned, "banned_until": until, "ban_reason": "x"}).Error)
	}
	ban(time.Now().Add(time.Hour))
	if h.JoinCommunity(public, &m.Profile, conn) == nil {
		t.Error("banido não entra")
	}
	ok(t, h.LeaveCommunity(public, &m.Profile, conn))
	if member(public).Status != db_enums.CommunityMemberStatusTypeBanned {
		t.Error("sair não remove o banimento")
	}
	ban(time.Now().Add(-time.Hour))
	ok(t, h.ExpireCommunityBan(public.ID, m.Profile.ID, conn))
	if got := member(public); got.Status != db_enums.CommunityMemberStatusTypeLeft || got.BannedUntil != nil || got.BanReason != "" {
		t.Errorf("banimento vencido: %+v", got)
	}

	for _, err := range []error{
		h.JoinCommunity(nil, &m.Profile, conn), h.LeaveCommunity(public, nil, conn),
		second(h.GetCommunityMemberByProfile(nil, &m.Profile, conn)),
		second(h.DoesProfileAreCommunityMember(public, nil, conn)),
		second(h.CanProfileAccessCommunityMetadata(nil, nil, conn)),
		second(h.ListCommunityMembers(nil, 0, 20, conn)),
	} {
		if err == nil {
			t.Error("argumento nulo aceito")
		}
	}
}

func second[T any](_ T, err error) error { return err }

func TestRolesAndPermissions(t *testing.T) {
	conn := testenv.DB(t)
	owner := testenv.NewAccount(t, conn, "dona")
	mod := testenv.NewAccount(t, conn, "mod")
	plain := testenv.NewAccount(t, conn, "membro")
	outsider := testenv.NewAccount(t, conn, "fora")
	c := testenv.NewCommunity(t, conn, owner, "com", "")
	other := testenv.NewCommunity(t, conn, owner, "outra", "")
	modRole := testenv.Role(t, conn, c.ID, 27)
	testenv.Join(t, conn, c.ID, mod, modRole)
	testenv.Join(t, conn, c.ID, plain)

	positions := func(a *testenv.Account) map[uint8]bool {
		out := map[uint8]bool{}
		for _, r := range must(h.GetProfileCommunityRoles(&a.Profile, c, conn)) {
			out[r.Position] = true
		}
		return out
	}
	if p := positions(owner); len(p) != 3 || !p[0] || !p[254] || !p[255] {
		t.Errorf("dono: %v", p)
	}
	if p := positions(plain); len(p) != 2 || !p[254] || !p[255] {
		t.Errorf("membro: %v", p)
	}
	if p := positions(outsider); len(p) != 1 || !p[255] {
		t.Errorf("de fora: %v", p)
	}
	has := func(a *testenv.Account, perm db_enums.CommunityPerm) bool {
		return h.ProfileHasCommunityPermission(&a.Profile, c, perm, conn)
	}
	if !has(owner, db_enums.CommunityPermManage) || !has(mod, db_enums.CommunityPermPostDelete) || has(plain, db_enums.CommunityPermPostDelete) || !has(plain, db_enums.CommunityPermPost) {
		t.Error("permissões")
	}
	if !h.ProfileCanPostCommunity(&plain.Profile, c, conn) || h.ProfileHasCommunityPermission(nil, c, db_enums.CommunityPermPost, conn) {
		t.Error("postar")
	}
	// Quem saiu perde os cargos.
	ok(t, h.LeaveCommunity(c, &mod.Profile, conn))
	if has(mod, db_enums.CommunityPermPostDelete) {
		t.Error("cargo de quem saiu não vale")
	}
	// Sem cargo de convidado na tabela, um vazio é devolvido.
	conn.Delete(&tables.CommunityRole{}, "community_id = ? AND position = 255", c.ID)
	if p := positions(outsider); !p[255] || has(outsider, db_enums.CommunityPermPost) {
		t.Error("convidado sintético")
	}

	if h.GetProfileCommunityPermsByRoles([]tables.CommunityRole{{Permissions: 2}, {Permissions: 8}}) != 10 {
		t.Error("soma")
	}
	if !h.ProfileHasPermissionCommunity(db_enums.CommunityPermAdmin, db_enums.CommunityPermManageEvents) || h.ProfileHasPermissionCommunity(0, db_enums.CommunityPermPost) {
		t.Error("admin implica tudo")
	}

	roles := must(h.ListCommunityRoles(c, conn))
	for i := 1; i < len(roles); i++ {
		if roles[i-1].Position > roles[i].Position {
			t.Fatal("cargos fora de ordem")
		}
	}
	if got := must(h.GetCommunityRoleByID(modRole.ID, c, conn)); got == nil || got.Name != "Moderador" {
		t.Error("cargo por id")
	}
	if must(h.GetCommunityRoleByID(modRole.ID, other, conn)) != nil {
		t.Error("cargo de outra comunidade")
	}
	member := must(h.GetCommunityMemberByProfile(c, &plain.Profile, conn))
	if must(h.GetCommunityMemberRole(c, member, &modRole, conn)) != nil {
		t.Error("ainda não tem o cargo")
	}
	ok(t, h.GiveCommunityRoleToMember(c, member, &modRole, conn))
	if must(h.GetCommunityMemberRole(c, member, &modRole, conn)) == nil {
		t.Error("cargo concedido")
	}
	if h.GiveCommunityRoleToMember(c, member, &modRole, conn) == nil {
		t.Error("cargo repetido")
	}
	for _, err := range []error{
		second(h.ListCommunityRoles(nil, conn)), second(h.GetCommunityRoleByID(0, c, conn)),
		second(h.GetCommunityMemberRole(nil, member, &modRole, conn)), h.GiveCommunityRoleToMember(c, nil, &modRole, conn),
		second(h.GetProfileCommunityRoles(nil, c, conn)),
	} {
		if err == nil {
			t.Error("argumento inválido aceito")
		}
	}

	rank := func(a, b *testenv.Account) bool {
		return must(h.OutranksInCommunity(c, a.Profile.ID, b.Profile.ID, conn))
	}
	// "plain" agora é moderador.
	if !rank(owner, plain) || rank(plain, owner) || !rank(plain, outsider) || rank(outsider, plain) || rank(plain, plain) || rank(owner, owner) {
		t.Error("hierarquia")
	}
}

func TestRestrictions(t *testing.T) {
	conn := testenv.DB(t)
	owner := testenv.NewAccount(t, conn, "dona")
	m := testenv.NewAccount(t, conn, "membro")
	c := testenv.NewCommunity(t, conn, owner, "com", "")
	restricted := func() bool { return must(h.ProfileRestrictedInCommunity(c.ID, m.Profile.ID, conn)) }
	post := &tables.Post{CommunityID: &c.ID}
	can := func(p *tables.Post) bool { return must(h.CanInteractInPostCommunity(p, m.Profile.ID, conn)) }
	set := func(values map[string]any) {
		ok(t, conn.Model(&tables.CommunityMember{}).Where("community_id = ? AND profile_id = ?", c.ID, m.Profile.ID).Updates(values).Error)
	}

	if restricted() || !can(post) || !can(nil) || !can(&tables.Post{}) {
		t.Fatal("sem restrição")
	}
	testenv.Join(t, conn, c.ID, m)
	set(map[string]any{"muted_until": time.Now().Add(time.Hour)})
	if !restricted() || can(post) {
		t.Error("mutado")
	}
	set(map[string]any{"muted_until": time.Now().Add(-time.Hour)})
	if restricted() {
		t.Error("mute vencido")
	}
	set(map[string]any{"status": db_enums.CommunityMemberStatusTypeBanned})
	if !restricted() {
		t.Error("banimento permanente")
	}
	set(map[string]any{"banned_until": time.Now().Add(-time.Hour)})
	if restricted() {
		t.Error("banimento vencido")
	}
}

func TestChannels(t *testing.T) {
	conn := testenv.DB(t)
	owner := testenv.NewAccount(t, conn, "dona")
	outsider := testenv.NewAccount(t, conn, "fora")
	c := testenv.NewCommunity(t, conn, owner, "com", "")
	ownerMember := must(h.GetCommunityMemberByProfile(c, &owner.Profile, conn))

	all := must(h.ListCommunityChannels(c, ownerMember, conn))
	guest := must(h.ListCommunityChannels(c, nil, conn))
	if len(all) != 8 || len(guest) != 8 {
		t.Fatalf("canais: %d e %d", len(all), len(guest))
	}
	general := testenv.Channel(t, conn, c.ID, "geral")
	news := testenv.Channel(t, conn, c.ID, "anúncios")
	perms := func(id uint64, m *tables.CommunityMember) db_enums.CommunityPerm {
		return must(h.GetCommunityChannelByID(id, c, m, conn)).Permissions
	}
	if perms(general.ID, nil)&db_enums.CommunityPermPost == 0 || perms(news.ID, nil)&db_enums.CommunityPermPost != 0 {
		t.Error("convidado: escreve em geral, só lê anúncios")
	}
	if !h.ProfileHasPermissionCommunity(perms(news.ID, ownerMember), db_enums.CommunityPermPost) {
		t.Error("o dono escreve em anúncios")
	}

	// Canal oculto para convidados.
	guestRole := testenv.Role(t, conn, c.ID, 255)
	ok(t, conn.Model(&tables.CommunityChannelRolePerm{}).Where("community_channel_id = ? AND community_role_id = ?", general.ID, guestRole.ID).
		Updates(map[string]any{"allowed_perms": 0, "denied_perms": db_enums.CommunityPermViewChannels}).Error)
	if got := must(h.GetCommunityChannelByID(general.ID, c, nil, conn)); got != nil {
		t.Error("canal oculto")
	}
	if got := must(h.ListCommunityChannels(c, nil, conn)); len(got) != 7 {
		t.Errorf("lista sem o oculto: %d", len(got))
	}
	// Sobrescrita por membro devolve o acesso.
	testenv.Join(t, conn, c.ID, outsider)
	ok(t, conn.Omit("CommunityChannel", "CommunityMember").Create(&tables.CommunityChannelMemberPerm{CommunityChannelID: general.ID, CommunityID: c.ID, ProfileID: outsider.Profile.ID, DeniedPerms: db_enums.CommunityPermPost}).Error)
	member := must(h.GetCommunityMemberByProfile(c, &outsider.Profile, conn))
	if perms(general.ID, member)&db_enums.CommunityPermPost != 0 {
		t.Error("sobrescrita de membro")
	}

	other := testenv.NewCommunity(t, conn, owner, "outra", db_enums.CommunityVisibilityTypePrivate)
	if _, err := h.ListCommunityChannels(other, nil, conn); err == nil {
		t.Error("comunidade privada sem ser membro")
	}
	if got := must(h.GetCommunityChannelByID(general.ID, other, must(h.GetCommunityMemberByProfile(other, &owner.Profile, conn)), conn)); got != nil {
		t.Error("canal de outra comunidade")
	}
	if _, err := h.GetCommunityChannelByID(0, c, nil, conn); err == nil {
		t.Error("id zero")
	}
	if _, err := h.ListCommunityChannels(nil, nil, conn); err == nil {
		t.Error("comunidade nula")
	}
}
