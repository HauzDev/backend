package db_helpers_test

import (
	"testing"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	h "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

func TestSocial(t *testing.T) {
	conn := testenv.DB(t)
	a, b := testenv.NewAccount(t, conn, "ana"), testenv.NewAccount(t, conn, "bia")
	allows := func(viewer uint64, audience db_enums.ProfileAudience) bool {
		return must(h.AudienceAllows(&a.Profile, viewer, audience, conn))
	}
	following := func() bool { return must(h.IsFollowing(b.Profile.ID, a.Profile.ID, conn)) }

	if must(h.GetFollow(b.Profile.ID, a.Profile.ID, conn)) != nil || following() {
		t.Fatal("sem seguimento")
	}
	testenv.Follow(t, conn, b, a)
	if !following() || !allows(b.Profile.ID, db_enums.ProfileAudienceFollowers) || allows(b.Profile.ID, db_enums.ProfileAudienceFriends) {
		t.Error("seguidor")
	}
	conn.Model(&tables.ProfileFollow{}).Where("follower_id = ?", b.Profile.ID).Update("status", "pending")
	if following() || must(h.GetFollow(b.Profile.ID, a.Profile.ID, conn)).Status != "pending" {
		t.Error("pendente não é seguir")
	}
	conn.Model(&tables.ProfileFollow{}).Where("follower_id = ?", b.Profile.ID).Update("status", "accepted")
	testenv.Follow(t, conn, a, b)
	if !must(h.AreFriends(a.Profile.ID, b.Profile.ID, conn)) || must(h.AreBestFriends(a.Profile.ID, b.Profile.ID, conn)) {
		t.Error("amizade")
	}
	conn.Model(&tables.ProfileFollow{}).Where("follower_id = ?", a.Profile.ID).Update("is_best_friend", true)
	if must(h.AreBestFriends(a.Profile.ID, b.Profile.ID, conn)) {
		t.Error("melhor amizade precisa ser mútua")
	}
	conn.Model(&tables.ProfileFollow{}).Where("follower_id = ?", b.Profile.ID).Update("is_best_friend", true)
	if !must(h.AreBestFriends(a.Profile.ID, b.Profile.ID, conn)) || !allows(b.Profile.ID, db_enums.ProfileAudienceBestFriends) || !allows(b.Profile.ID, db_enums.ProfileAudienceFriends) {
		t.Error("melhores amigos")
	}

	if !allows(a.Profile.ID, db_enums.ProfileAudienceNobody) || allows(b.Profile.ID, db_enums.ProfileAudienceNobody) {
		t.Error("NOBODY: só o dono")
	}
	if !allows(0, db_enums.ProfileAudienceEveryone) || !allows(0, "") || allows(0, db_enums.ProfileAudienceFollowers) || allows(b.Profile.ID, "INVENTADA") {
		t.Error("anônimo e público inválido")
	}
	if must(h.AudienceAllows(nil, 1, db_enums.ProfileAudienceEveryone, conn)) || must(h.CanSeeProfileContent(nil, 1, conn)) {
		t.Error("dono nulo")
	}

	c := testenv.NewAccount(t, conn, "caio")
	sees := func(viewer uint64) bool { return must(h.CanSeeProfileContent(&a.Profile, viewer, conn)) }
	if !sees(0) {
		t.Error("perfil público")
	}
	a.Profile.IsPrivate = true
	if sees(0) || sees(c.Profile.ID) || !sees(b.Profile.ID) || !sees(a.Profile.ID) {
		t.Error("perfil privado")
	}
}

func TestBlocks(t *testing.T) {
	conn := testenv.DB(t)
	a, b := testenv.NewAccount(t, conn, "ana"), testenv.NewAccount(t, conn, "bia")
	between := func() bool { return must(h.IsBlockedBetween(a.Profile.ID, b.Profile.ID, conn)) }
	if between() {
		t.Fatal("sem bloqueio")
	}
	testenv.Block(t, conn, b, a)
	if !between() || must(h.HasBlocked(a.Profile.ID, b.Profile.ID, conn)) || !must(h.HasBlocked(b.Profile.ID, a.Profile.ID, conn)) {
		t.Fatal("o bloqueio tem direção, mas vale para os dois")
	}
}

func TestProfilesAndOrganizations(t *testing.T) {
	conn := testenv.DB(t)
	boss := testenv.NewAccount(t, conn, "Chefe")
	staff := testenv.NewAccount(t, conn, "staff")
	invited := testenv.NewAccount(t, conn, "convidada")
	outsider := testenv.NewAccount(t, conn, "fora")
	org := testenv.NewOrg(t, conn, boss, "empresa")
	org.Add(t, conn, staff, "accepted", org.Manager)
	org.Add(t, conn, invited, "pending")
	o := &org.Organization

	if must(h.GetProfileByUsername("  CHEFE ", conn)).ID != boss.Profile.ID || must(h.GetProfileByUsername("nada", conn)) != nil {
		t.Error("por username")
	}
	if must(h.GetProfileByID(boss.Profile.ID, conn)).Username != "Chefe" || must(h.GetProfileByID(5, conn)) != nil {
		t.Error("por id")
	}
	if must(h.GetProfileByUser(&boss.User, conn)).ID != boss.Profile.ID {
		t.Error("por usuário")
	}
	zero, missing := uint64(0), uint64(12345)
	for _, u := range []*tables.User{{}, {ProfileID: &zero}, {ProfileID: &missing}} {
		if must(h.GetProfileByUser(u, conn)) != nil {
			t.Error("usuário sem perfil")
		}
	}
	if must(h.GetUserByProfile(boss.Profile, conn)).ID != boss.User.ID || must(h.GetUserByProfile(org.Profile, conn)) != nil {
		t.Error("usuário do perfil")
	}

	if must(h.GetOrganizationByID(o.ID, conn)).ID != o.ID || must(h.GetOrganizationByID(1, conn)) != nil {
		t.Error("organização por id")
	}
	if must(h.GetOrganizationByProfile(org.Profile, conn)).ID != o.ID || must(h.GetOrganizationByProfile(boss.Profile, conn)) != nil {
		t.Error("organização por perfil")
	}
	if must(h.GetProfileByOrganization(o, conn)).ID != org.Profile.ID || must(h.GetProfileByOrganizationID(o.ID, conn)).ID != org.Profile.ID {
		t.Error("perfil da organização")
	}
	if _, err := h.GetProfileByOrganizationID(1, conn); err == nil {
		t.Error("organização inexistente")
	}
	if must(h.GetOrganizationByUser(o.ID, &staff.User, conn)) == nil || must(h.GetOrganizationByUser(o.ID, &invited.User, conn)) != nil ||
		must(h.GetOrganizationByUser(o.ID, &outsider.User, conn)) != nil || must(h.GetOrganizationByUser(1, &staff.User, conn)) != nil {
		t.Error("organização do usuário")
	}

	member := func(a *testenv.Account) bool { return must(h.IsUserOrganizationMember(&a.User, o, conn)) }
	if !member(boss) || !member(staff) || member(invited) || member(outsider) {
		t.Error("membros")
	}
	if m := must(h.GetOrganizationMemberByUserAndOrganization(&invited.User, o, conn)); m == nil || m.Status != "pending" {
		t.Error("pendente")
	}
	roles := must(h.GetOrganizationUserRoles(&staff.User, o, conn))
	if len(roles) != 2 {
		t.Fatalf("gerente + membro: %+v", roles)
	}
	if h.GetUserOrganizationPermsByRoles(roles) != org.Manager.Permissions {
		t.Error("soma das permissões")
	}
	if got := must(h.GetOrganizationMemberRoles(&tables.OrganizationMember{OrganizationID: o.ID, UserID: invited.User.ID}, conn)); len(got) != 1 || got[0].Position != 255 {
		t.Errorf("todo membro tem o cargo 255: %+v", got)
	}
	if _, err := h.GetOrganizationUserRoles(&invited.User, o, conn); err == nil {
		t.Error("pendente não tem cargos")
	}
	can := func(a *testenv.Account, p db_enums.OrganizationRolePerm) bool {
		return h.UserHaveOrganizationPerm(&a.User, o, p, conn)
	}
	if !can(boss, db_enums.OrganizationRolePermAuditLogView) || !can(staff, db_enums.OrganizationRolePermPost) ||
		can(staff, db_enums.OrganizationRolePermAuditLogView) || can(invited, db_enums.OrganizationRolePermPost) || can(outsider, db_enums.OrganizationRolePermPost) {
		t.Error("permissões")
	}
	if h.UserHaveOrganizationPerm(nil, o, 0, conn) || h.UserHaveOrganizationPerm(&boss.User, nil, 0, conn) {
		t.Error("argumentos nulos")
	}
	if !h.HasPermissionOrganization(uint64(db_enums.OrganizationRolePermAdmin), db_enums.OrganizationRolePermPostVote) || h.HasPermissionOrganization(0, db_enums.OrganizationRolePermPost) {
		t.Error("admin implica tudo")
	}
	for _, err := range []error{
		second(h.GetOrganizationMemberByUserAndOrganization(nil, o, conn)), second(h.IsUserOrganizationMember(&boss.User, nil, conn)),
		second(h.GetOrganizationMemberRoles(nil, conn)), second(h.GetOrganizationUserRoles(nil, o, conn)),
		second(h.GetOrganizationByUser(o.ID, nil, conn)), second(h.GetProfileByOrganization(nil, conn)),
	} {
		if err == nil {
			t.Error("argumento nulo aceito")
		}
	}

	access := h.UserHasAccessToProfile(&staff.User, &org.Profile, conn)
	if !access.Access || !access.IsOrg || access.IsUser || access.Org.ID != o.ID {
		t.Errorf("%+v", access)
	}
	if a := h.UserHasAccessToProfile(&staff.User, &staff.Profile, conn); !a.Access || !a.IsUser {
		t.Errorf("%+v", a)
	}
	for _, a := range []h.UserHasAccessToProfileType{
		h.UserHasAccessToProfile(&outsider.User, &org.Profile, conn), h.UserHasAccessToProfile(&outsider.User, &staff.Profile, conn), h.UserHasAccessToProfile(nil, &staff.Profile, conn),
	} {
		if a.Access || a.Err != nil {
			t.Errorf("%+v", a)
		}
	}

	oa, err := h.GetOrgAccess(o.ID, staff.User.ID, conn)
	ok(t, err)
	if oa.Restricted() {
		t.Error("sem restrição")
	}
	community := testenv.NewCommunity(t, conn, outsider, "com", "")
	conn.Model(&tables.OrganizationMember{}).Where("user_id = ?", staff.User.ID).Update("communities_restricted", true)
	ok(t, conn.Omit("Member", "Community").Create(&tables.OrganizationMemberCommunity{OrganizationID: o.ID, UserID: staff.User.ID, CommunityID: community.ID}).Error)
	oa, err = h.GetOrgAccess(o.ID, staff.User.ID, conn)
	ok(t, err)
	if !oa.Communities.Restricted() || !oa.Communities.Can(community.ID) || oa.Communities.Can(community.ID+1) {
		t.Errorf("%+v", oa)
	}
	ok(t, h.SetOrgAccessPolicy(o.ID, tables.OrgAccessSubjectMember, staff.User.ID, tables.OrgAccessTargetCommunity, tables.OrgAccessModeBlock, []uint64{community.ID}, conn))
	oa, err = h.GetOrgAccess(o.ID, staff.User.ID, conn)
	ok(t, err)
	if oa.Communities.Can(community.ID) {
		t.Error("bloqueada")
	}
}

func TestActorFromUserOrOrganization(t *testing.T) {
	conn := testenv.DB(t)
	boss := testenv.NewAccount(t, conn, "chefe")
	staff := testenv.NewAccount(t, conn, "staff")
	outsider := testenv.NewAccount(t, conn, "fora")
	org := testenv.NewOrg(t, conn, boss, "empresa")
	org.Add(t, conn, staff, "accepted")
	id, missing := org.Organization.ID, uint64(1)

	actor := func(u *tables.User, orgID *uint64, perm db_enums.OrganizationRolePerm) (*h.AuthUserOrOrgType, error) {
		return h.GetProfileFromUserOrOrganizationWithPerm(u, orgID, perm, conn)
	}
	a, err := actor(&boss.User, nil, 0)
	ok(t, err)
	if *a.Type != h.AuthUOOTUser || a.Profile.ID != boss.Profile.ID || a.Organization != nil || !*a.HasProfilePerms {
		t.Fatalf("%+v", a)
	}
	a, err = actor(&boss.User, &id, db_enums.OrganizationRolePermPost)
	ok(t, err)
	if *a.Type != h.AuthUOOTOrg || a.Profile.ID != org.Profile.ID || a.Organization.ID != id || a.OrganizationMember.UserID != boss.User.ID {
		t.Fatalf("%+v", a)
	}
	for name, c := range map[string]struct {
		u    *tables.User
		org  *uint64
		perm db_enums.OrganizationRolePerm
	}{
		"sem usuário":   {nil, nil, 0},
		"sem perfil":    {&tables.User{}, nil, 0},
		"org inválida":  {&boss.User, &missing, 0},
		"não membro":    {&outsider.User, &id, 0},
		"sem permissão": {&staff.User, &id, db_enums.OrganizationRolePermPost},
	} {
		if _, err := actor(c.u, c.org, c.perm); err == nil {
			t.Error(name)
		}
	}
}

func createPost(conn *gorm.DB, author *tables.Profile, user *tables.User, c *tables.Community, ch *tables.CommunityChannel, kind db_enums.PostType, parent *uint64) (*tables.Post, error) {
	title := "título"
	return h.CreatePost([]tables.PostFragment{{Type: db_enums.PostFragmentText, Content: "oi"}}, author, user, c, ch, &title, kind, parent, conn)
}

func TestCreatePost(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")
	stranger := testenv.NewAccount(t, conn, "estranha")
	org := testenv.NewOrg(t, conn, a, "empresa")
	c := testenv.NewCommunity(t, conn, a, "com", "")
	member := must(h.GetCommunityMemberByProfile(c, &a.Profile, conn))
	general := must(h.GetCommunityChannelByID(testenv.Channel(t, conn, c.ID, "geral").ID, c, member, conn))

	p, err := createPost(conn, &a.Profile, &a.User, nil, nil, db_enums.PostTypePost, nil)
	ok(t, err)
	if p.ID == 0 || p.Title != "título" || p.Profile.ID != a.Profile.ID || p.OrgUserID != nil || len(p.Fragments) != 1 || p.Fragments[0].ID == 0 {
		t.Fatalf("%+v", p)
	}
	p, err = createPost(conn, &a.Profile, &a.User, c, general, db_enums.PostTypePost, nil)
	ok(t, err)
	if *p.CommunityID != c.ID || *p.CommunityChannelID != general.ID {
		t.Fatalf("%+v", p)
	}
	p, err = createPost(conn, &org.Profile, &a.User, nil, nil, db_enums.PostTypePost, nil)
	ok(t, err)
	if p.OrgUserID == nil || *p.OrgUserID != a.User.ID {
		t.Error("autor humano da postagem da organização")
	}
	if _, err := createPost(conn, &org.Profile, &stranger.User, nil, nil, db_enums.PostTypePost, nil); err == nil {
		t.Error("sem permissão na organização")
	}
	category := &tables.CommunityChannel{CommunityID: c.ID, Type: db_enums.CommunityChannelTypeCategory, Permissions: db_enums.CommunityPermAdmin}
	foreign := &tables.CommunityChannel{CommunityID: 1, Type: db_enums.CommunityChannelTypeForum, Permissions: db_enums.CommunityPermAdmin}
	for name, ch := range map[string]*tables.CommunityChannel{"sem canal": nil, "categoria": category, "outra comunidade": foreign} {
		if _, err := createPost(conn, &a.Profile, &a.User, c, ch, db_enums.PostTypePost, nil); err == nil {
			t.Error(name)
		}
	}
	// Cada tipo de ação exige a sua permissão no canal.
	only := func(perm db_enums.CommunityPerm) *tables.CommunityChannel {
		ch := *general
		ch.Permissions = perm
		return &ch
	}
	parent := p.ID
	cases := []struct {
		perm   db_enums.CommunityPerm
		kind   db_enums.PostType
		parent *uint64
		want   bool
	}{
		{db_enums.CommunityPermPost, db_enums.PostTypePost, nil, true},
		{db_enums.CommunityPermPost, db_enums.PostTypePost, &parent, false},
		{db_enums.CommunityPermComment, db_enums.PostTypePost, &parent, true},
		{db_enums.CommunityPermPost, db_enums.PostTypeEvent, nil, false},
		{db_enums.CommunityPermManageEvents, db_enums.PostTypeEvent, nil, true},
	}
	for i, k := range cases {
		_, err := createPost(conn, &a.Profile, &a.User, c, only(k.perm), k.kind, k.parent)
		if (err == nil) != k.want {
			t.Errorf("caso %d: %v", i, err)
		}
	}
}

func TestPostVisibility(t *testing.T) {
	conn := testenv.DB(t)
	author, viewer := testenv.NewAccount(t, conn, "autora"), testenv.NewAccount(t, conn, "leitora")
	c := testenv.NewCommunity(t, conn, author, "com", "")
	plain := testenv.NewPost(t, conn, author, "oi")
	inCommunity := testenv.NewPost(t, conn, author, "na comunidade", testenv.InChannel(testenv.Channel(t, conn, c.ID, "geral")))

	sees := func(p *tables.Post, who *testenv.Account) bool {
		var profile *tables.Profile
		if who != nil {
			profile = &who.Profile
		}
		return h.ProfileCanSeePost(p, profile, conn)
	}
	set := func(values map[string]any) {
		ok(t, conn.Model(&tables.Profile{}).Where("id = ?", author.Profile.ID).Updates(values).Error)
	}
	if !sees(plain, viewer) || !sees(plain, nil) || sees(nil, viewer) || sees(&tables.Post{}, viewer) {
		t.Fatal("público")
	}
	set(map[string]any{"is_private": true})
	if sees(plain, viewer) || sees(plain, nil) || !sees(plain, author) || !sees(inCommunity, viewer) {
		t.Fatal("perfil privado")
	}
	testenv.Follow(t, conn, viewer, author)
	if !sees(plain, viewer) {
		t.Fatal("seguidora aceita")
	}
	set(map[string]any{"is_private": false})
	if !sees(plain, viewer) {
		t.Error("perfil público")
	}
	if sees(&tables.Post{TableID: tables.TableID{ID: 1}, ProfileID: 12345}, viewer) {
		t.Error("autor inexistente")
	}

	got := must(h.GetPostByIDAndProfile(plain.ID, &viewer.Profile, conn))
	if got.Profile.ID != author.Profile.ID || len(got.Fragments) != 1 {
		t.Fatal("GetPostByIDAndProfile")
	}
	fragment := must(h.GetPostFragmentByIdAndProfile(plain.ID, plain.Fragments[0].ID, viewer.Profile, conn))
	if fragment == nil || fragment.Content != "oi" {
		t.Error("fragmento")
	}
	if must(h.GetPostFragmentByIdAndProfile(inCommunity.ID, plain.Fragments[0].ID, viewer.Profile, conn)) != nil {
		t.Error("fragmento de outra postagem")
	}

	testenv.Block(t, conn, viewer, author)
	if sees(plain, viewer) || sees(inCommunity, viewer) {
		t.Error("bloqueio vale até na comunidade")
	}
	if _, err := h.GetPostByIDAndProfile(plain.ID, &viewer.Profile, conn); err == nil {
		t.Error("bloqueada")
	}
	if got := h.FilterVisiblePosts([]tables.Post{*plain, *inCommunity}, &viewer.Profile, conn); len(got) != 0 {
		t.Error("filtro")
	}
	if got := h.FilterVisiblePosts([]tables.Post{*plain}, &author.Profile, conn); len(got) != 1 {
		t.Error("autora vê")
	}
	conn.Model(&tables.Post{}).Where("id = ?", plain.ID).Update("deleted", true)
	if _, err := h.GetPostByIDAndProfile(plain.ID, &author.Profile, conn); err == nil {
		t.Error("apagada")
	}
}

func TestLikes(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")
	p := testenv.NewPost(t, conn, a, "oi")
	get := func() *tables.PostLike { return must(h.GetPostLikeByProfileAndPost(&a.Profile, p, conn)) }
	if get() != nil {
		t.Fatal("sem voto")
	}
	if _, err := h.ModifyPostLike(&a.Profile, p, db_enums.PostLikeTypeLike, conn); err == nil {
		t.Error("não há o que modificar")
	}
	if h.DeletePostLike(&a.Profile, p, conn) == nil {
		t.Error("não há o que apagar")
	}
	like := must(h.CreatePostLike(&a.Profile, p, db_enums.PostLikeTypeLike, conn))
	if like.Type != db_enums.PostLikeTypeLike || get() == nil {
		t.Fatal("criado")
	}
	if _, err := h.CreatePostLike(&a.Profile, p, db_enums.PostLikeTypeDislike, conn); err == nil {
		t.Error("voto duplicado")
	}
	must(h.ModifyPostLike(&a.Profile, p, db_enums.PostLikeTypeDislike, conn))
	if get().Type != db_enums.PostLikeTypeDislike {
		t.Error("modificado")
	}
	ok(t, h.DeletePostLike(&a.Profile, p, conn))
	if get() != nil {
		t.Error("apagado")
	}
	for _, err := range []error{
		second(h.GetPostLikeByProfileAndPost(nil, p, conn)), second(h.CreatePostLike(&a.Profile, nil, db_enums.PostLikeTypeLike, conn)),
		second(h.CreatePostLike(&a.Profile, p, "X", conn)), second(h.ModifyPostLike(&a.Profile, p, "X", conn)),
		second(h.ModifyPostLike(nil, p, db_enums.PostLikeTypeLike, conn)), h.DeletePostLike(&a.Profile, &tables.Post{}, conn),
	} {
		if err == nil {
			t.Error("argumento inválido aceito")
		}
	}
}

func TestPolls(t *testing.T) {
	conn := testenv.DB(t)
	author, voter, other := testenv.NewAccount(t, conn, "autora"), testenv.NewAccount(t, conn, "votante"), testenv.NewAccount(t, conn, "outra")
	p := testenv.NewPost(t, conn, author, "", testenv.WithPoll(time.Hour))
	poll := &p.Fragments[0]
	option := &poll.Options[0]
	text := testenv.NewPost(t, conn, author, "texto")

	if got := must(h.GetPostPollOptionByIdAndPoll(option.ID, poll, p, conn)); got == nil || got.Option != "a" {
		t.Fatal("opção")
	}
	for name, got := range map[string]*tables.PollOption{
		"id zero": must(h.GetPostPollOptionByIdAndPoll(0, poll, p, conn)), "outro post": must(h.GetPostPollOptionByIdAndPoll(option.ID, poll, text, conn)),
		"inexistente": must(h.GetPostPollOptionByIdAndPoll(1, poll, p, conn)),
	} {
		if got != nil {
			t.Error(name)
		}
	}
	textFragment := &text.Fragments[0]
	if _, err := h.GetPostPollOptionByIdAndPoll(option.ID, textFragment, text, conn); err == nil {
		t.Error("fragmento que não é enquete")
	}

	if must(h.GetPostPollVoteByProfilePollAndPost(&voter.Profile, poll, p, conn)) != nil {
		t.Fatal("ainda não votou")
	}
	vote := must(h.CreatePostPollVote(&voter.Profile, poll, p, option, conn))
	if vote.OptionID != option.ID || must(h.GetPostPollVoteByProfilePollAndPost(&voter.Profile, poll, p, conn)) == nil {
		t.Fatal("voto")
	}
	if _, err := h.CreatePostPollVote(&voter.Profile, poll, p, &poll.Options[1], conn); err == nil {
		t.Error("voto duplo")
	}
	for _, err := range []error{
		second(h.GetPostPollVoteByProfilePollAndPost(&voter.Profile, poll, text, conn)),
		second(h.GetPostPollVoteByProfilePollAndPost(&voter.Profile, textFragment, text, conn)),
		second(h.CreatePostPollVote(&voter.Profile, poll, p, nil, conn)),
		second(h.CreatePostPollVote(&voter.Profile, textFragment, text, option, conn)),
	} {
		if err == nil {
			t.Error("argumento inválido aceito")
		}
	}

	view := func(viewer uint64) *tables.PostFragment {
		got := tables.Post{}
		ok(t, conn.Preload("Fragments.Options").First(&got, "id = ?", p.ID).Error)
		h.ApplyPollVisibility(&got, viewer, conn)
		return &got.Fragments[0]
	}
	hidden := func(f *tables.PostFragment) bool { return f.Options[0].Votes == nil && f.Options[1].Votes == nil }
	if !hidden(view(other.Profile.ID)) || !hidden(view(0)) || hidden(view(author.Profile.ID)) {
		t.Error("só quem votou ou a autora vê")
	}
	if f := view(voter.Profile.ID); hidden(f) || f.MyVote == nil || *f.MyVote != option.ID {
		t.Error("votante vê e tem my_vote")
	}
	// Vale também para a enquete da postagem citada.
	quote := tables.Post{Parent: p}
	h.ApplyPollVisibility(&quote, other.Profile.ID, conn)
	if !hidden(&p.Fragments[0]) {
		t.Error("enquete do pai")
	}
	h.ApplyPollVisibility(nil, 0, conn)
	conn.Model(&tables.PostFragment{}).Where("id = ?", poll.ID).Update("ends_at", time.Now().Add(-time.Minute))
	posts := []tables.Post{{}}
	ok(t, conn.Preload("Fragments.Options").First(&posts[0], "id = ?", p.ID).Error)
	h.ApplyPollVisibilityAll(posts, other.Profile.ID, conn)
	if hidden(&posts[0].Fragments[0]) {
		t.Error("encerrada: todos veem")
	}
}

func TestHistory(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")
	p, q := testenv.NewPost(t, conn, a, "1"), testenv.NewPost(t, conn, a, "2")
	ok(t, h.MarkPostsSeen(a.Profile.ID, nil, conn))
	ok(t, h.MarkPostsSeen(a.Profile.ID, []uint64{p.ID}, conn))
	var first tables.ProfilePostHistory
	ok(t, conn.First(&first).Error)
	time.Sleep(5 * time.Millisecond)
	ok(t, h.MarkPostsSeen(a.Profile.ID, []uint64{p.ID}, conn))
	var again tables.ProfilePostHistory
	ok(t, conn.First(&again).Error)
	if !again.At.After(first.At) || count(t, conn, &tables.ProfilePostHistory{}, "true") != 1 {
		t.Error("ver de novo só atualiza a data")
	}
	posts := []tables.Post{*p, *q}
	ok(t, h.MarkSeenPosts(posts, a.Profile.ID, conn))
	if !posts[0].Seen || posts[1].Seen {
		t.Error("Seen")
	}
	ok(t, h.MarkSeenPosts(nil, a.Profile.ID, conn))
}

func TestProfileFeed(t *testing.T) {
	conn := testenv.DB(t)
	me := testenv.NewAccount(t, conn, "eu")
	best := testenv.NewAccount(t, conn, "melhor")
	followed := testenv.NewAccount(t, conn, "seguida")
	stranger := testenv.NewAccount(t, conn, "estranha")
	feed := func(limit int) []tables.Post { return *must(h.BuildProfileFeedQuery(me.Profile.ID, limit, nil, conn)) }
	if len(feed(10)) != 0 {
		t.Fatal("feed vazio")
	}

	testenv.Befriend(t, conn, me, best)
	conn.Model(&tables.ProfileFollow{}).Where("follower_id = ?", me.Profile.ID).Update("is_best_friend", true)
	testenv.Follow(t, conn, me, followed)
	community := testenv.NewCommunity(t, conn, stranger, "com", "")
	secret := testenv.NewCommunity(t, conn, stranger, "secreta", db_enums.CommunityVisibilityTypePrivate)

	old := testenv.NewPost(t, conn, followed, "antiga")
	popular := testenv.NewPost(t, conn, followed, "popular")
	fromBest := testenv.NewPost(t, conn, best, "do melhor amigo")
	fromCommunity := testenv.NewPost(t, conn, stranger, "da comunidade", testenv.InChannel(testenv.Channel(t, conn, community.ID, "geral")))
	unfollowed := testenv.NewPost(t, conn, stranger, "de quem não sigo")
	testenv.NewPost(t, conn, stranger, "secreta", testenv.InChannel(testenv.Channel(t, conn, secret.ID, "geral")))
	deleted := testenv.NewPost(t, conn, followed, "apagada")
	conn.Model(deleted).Update("deleted", true)
	must(h.CreatePostLike(&me.Profile, popular, db_enums.PostLikeTypeLike, conn))
	ok(t, h.MarkPostsSeen(me.Profile.ID, []uint64{old.ID}, conn))

	got := feed(10)
	ids := map[uint64]int{}
	for i, p := range got {
		ids[p.ID] = i
	}
	for _, p := range []*tables.Post{fromBest, popular, fromCommunity} {
		if _, found := ids[p.ID]; !found {
			t.Fatalf("falta %q no feed", p.Fragments[0].Content)
		}
	}
	// As 4 não vistas entram todas (incluindo a da comunidade). Como acabaram antes do fim da página, a
	// camada de vistas completa as vagas que sobram (DOUGLAS.md, 9.2): a postagem já vista volta, marcada.
	if len(got) != 5 {
		t.Fatalf("%d postagens", len(got))
	}
	if _, found := ids[unfollowed.ID]; !found {
		t.Error("de quem não é seguido deveria entrar no feed")
	}
	if i, found := ids[old.ID]; !found || !got[i].Seen {
		t.Error("a camada de vistas deveria completar a página com a postagem já vista, marcada como Seen")
	}
	if got[ids[fromBest.ID]].Seen {
		t.Error("Seen")
	}
	if len(feed(2)) != 2 || len(feed(0)) != 5 || len(feed(1000)) != 5 {
		t.Error("limite")
	}

	// Com tudo visto, o feed volta a mostrar os já vistos.
	all := make([]uint64, len(got))
	for i := range got {
		all[i] = got[i].ID
	}
	ok(t, h.MarkPostsSeen(me.Profile.ID, all, conn))
	again := feed(10)
	if len(again) != 5 {
		t.Fatalf("%d postagens com tudo visto", len(again))
	}
	for _, p := range again {
		if !p.Seen {
			t.Error("Seen no feed repetido")
		}
	}
}

func TestFeedsHideCommentsFromUnfollowed(t *testing.T) {
	conn := testenv.DB(t)
	me := testenv.NewAccount(t, conn, "eu")
	followed := testenv.NewAccount(t, conn, "seguida")
	stranger := testenv.NewAccount(t, conn, "estranha")
	other := testenv.NewAccount(t, conn, "outra")
	testenv.Follow(t, conn, me, followed)
	c := testenv.NewCommunity(t, conn, stranger, "com", "")
	in := testenv.InChannel(testenv.Channel(t, conn, c.ID, "geral"))
	root := testenv.NewPost(t, conn, stranger, "raiz", in)
	shown := testenv.NewPost(t, conn, followed, "de seguida", in, testenv.ReplyTo(root))
	hidden := testenv.NewPost(t, conn, other, "de estranha", in, testenv.ReplyTo(root))

	check := func(name string, posts []tables.Post, wantShown bool) {
		t.Helper()
		ids := map[uint64]bool{}
		for _, p := range posts {
			ids[p.ID] = true
		}
		inThread := false
		for _, p := range posts {
			for _, r := range p.Thread {
				inThread = inThread || r.ID == shown.ID
				if r.ID == hidden.ID {
					t.Errorf("%s: comentário de estranha na sequência", name)
				}
			}
		}
		if !ids[root.ID] || ids[shown.ID] || ids[hidden.ID] || inThread != wantShown {
			t.Errorf("%s: %v", name, ids)
		}
	}
	// Comentário do próprio autor acompanha a postagem até para visitantes.
	own := testenv.NewPost(t, conn, stranger, "do autor", in, testenv.ReplyTo(root))
	visitor := must(h.TopPublicCommunityPosts(c, 0, conn))
	if len(visitor) != 1 || len(visitor[0].Thread) != 1 || visitor[0].Thread[0].ID != own.ID {
		t.Errorf("autor: %+v", visitor)
	}
	// Seguida comentando postagem de perfil de estranha leva a postagem ao feed.
	outside := testenv.NewPost(t, conn, stranger, "de fora")
	testenv.NewPost(t, conn, followed, "comentei", testenv.ReplyTo(outside))
	found := 0
	for _, p := range *must(h.BuildProfileFeedQuery(me.Profile.ID, 10, nil, conn)) {
		if p.ID == outside.ID && len(p.Thread) == 1 {
			found++
		}
	}
	if found != 1 {
		t.Errorf("postagem comentada por seguida: %d", found)
	}
	conn.Where("profile_id = ?", me.Profile.ID).Delete(&tables.ProfilePostHistory{})
	check("comunidade", *must(h.BuildCommunityFeed(&me.Profile, c, 0, 10, nil, conn)), true)
	check("visitante", must(h.TopPublicCommunityPosts(c, 0, conn)), false)
	conn.Where("profile_id = ?", me.Profile.ID).Delete(&tables.ProfilePostHistory{})
	check("inicial", *must(h.BuildProfileFeedQuery(me.Profile.ID, 10, nil, conn)), true)
}

func TestCommunityFeed(t *testing.T) {
	conn := testenv.DB(t)
	owner := testenv.NewAccount(t, conn, "dona")
	viewer := testenv.NewAccount(t, conn, "leitora")
	c := testenv.NewCommunity(t, conn, owner, "com", "")
	general := testenv.Channel(t, conn, c.ID, "geral")
	off := testenv.Channel(t, conn, c.ID, "off-topic")
	first := testenv.NewPost(t, conn, owner, "1", testenv.InChannel(general))
	testenv.NewPost(t, conn, owner, "2", testenv.InChannel(off))
	feed := func(channel uint64) ([]tables.Post, error) {
		got, err := h.BuildCommunityFeed(&viewer.Profile, c, channel, 0, nil, conn)
		if err != nil {
			return nil, err
		}
		return *got, nil
	}
	if got := must(feed(0)); len(got) != 2 {
		t.Fatalf("%d", len(got))
	}
	if got := must(feed(general.ID)); len(got) != 1 || got[0].ID != first.ID {
		t.Fatal("por canal")
	}
	if _, err := feed(1); err == nil {
		t.Error("canal inexistente")
	}
	conn.Delete(&tables.CommunityChannel{}, "community_id = ?", c.ID)
	if got := must(feed(0)); len(got) != 0 {
		t.Error("sem canais")
	}
	c.Visibility = db_enums.CommunityVisibilityTypePrivate
	if _, err := feed(0); err == nil {
		t.Error("privada")
	}
	if _, err := h.BuildCommunityFeed(nil, c, 0, 10, nil, conn); err == nil {
		t.Error("sem perfil")
	}
}

func TestNotify(t *testing.T) {
	conn := testenv.DB(t)
	a, b := testenv.NewAccount(t, conn, "ana"), testenv.NewAccount(t, conn, "bia")
	org := testenv.NewOrg(t, conn, a, "empresa")
	total := func() int64 { return count(t, conn, &tables.Notification{}, "true") }

	ok(t, h.Notify(a.Profile.ID, db_enums.NotificationFollow, &a.Profile.ID, nil, tables.NotificationDetails{}, conn))
	if total() != 0 {
		t.Fatal("não se notifica a si mesmo")
	}
	ok(t, h.Notify(a.Profile.ID, db_enums.NotificationFollow, &b.Profile.ID, nil, tables.NotificationDetails{Title: "k"}, conn))
	var n tables.Notification
	ok(t, conn.First(&n).Error)
	if n.Title != "k" || *n.ActorID != b.Profile.ID || n.ReadAt != nil {
		t.Fatalf("%+v", n)
	}
	must(h.GetUserSettings(a.User.ID, conn))
	conn.Model(&tables.UserSettings{}).Where("user_id = ?", a.User.ID).Update("notify_follows", false)
	ok(t, h.Notify(a.Profile.ID, db_enums.NotificationFollow, &b.Profile.ID, nil, tables.NotificationDetails{}, conn))
	if total() != 1 {
		t.Error("desligada")
	}
	ok(t, h.Notify(org.Profile.ID, db_enums.NotificationFollow, &b.Profile.ID, nil, tables.NotificationDetails{}, conn))
	if total() != 2 {
		t.Error("organização sempre recebe")
	}
	testenv.Block(t, conn, a, b)
	ok(t, h.Notify(a.Profile.ID, db_enums.NotificationModeration, &b.Profile.ID, nil, tables.NotificationDetails{}, conn))
	if total() != 2 {
		t.Error("bloqueado não notifica")
	}
}

func TestEventReminders(t *testing.T) {
	conn := testenv.DB(t)
	author, fan := testenv.NewAccount(t, conn, "autora"), testenv.NewAccount(t, conn, "fa")
	attend := func(startsIn time.Duration) *tables.Post {
		p := testenv.NewPost(t, conn, author, "", testenv.WithEvent(startsIn))
		ok(t, conn.Omit("Fragment", "Profile").Create(&tables.EventAttendee{FragmentID: p.Fragments[0].ID, ProfileID: fan.Profile.ID}).Error)
		return p
	}
	soon, started := attend(30*time.Minute), attend(-10*time.Minute)
	attend(4 * time.Hour)  // cedo demais
	attend(-2 * time.Hour) // atrasado demais
	gone := attend(time.Minute)
	conn.Model(gone).Update("deleted", true)

	for range 2 { // não repete
		ok(t, h.RunEventReminders(conn))
	}
	var list []tables.Notification
	ok(t, conn.Order("type").Find(&list).Error)
	if len(list) != 2 || list[0].Type != db_enums.NotificationEventReminder || *list[0].PostID != soon.ID ||
		list[1].Type != db_enums.NotificationEventStarted || *list[1].PostID != started.ID || list[0].ProfileID != fan.Profile.ID {
		t.Fatalf("%+v", list)
	}
}

func TestStartEventReminderJob(t *testing.T) {
	conn := testenv.DB(t)
	author := testenv.NewAccount(t, conn, "autora")
	p := testenv.NewPost(t, conn, author, "", testenv.WithEvent(10*time.Minute))
	ok(t, conn.Omit("Fragment", "Profile").Create(&tables.EventAttendee{FragmentID: p.Fragments[0].ID, ProfileID: author.Profile.ID}).Error)
	h.StartEventReminderJob()
	for range 200 {
		if count(t, conn, &tables.EventAttendee{}, "reminder_sent") == 1 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("o job não rodou")
}

func TestProfileXP(t *testing.T) {
	conn := testenv.DB(t)
	a, b := testenv.NewAccount(t, conn, "ana"), testenv.NewAccount(t, conn, "bia")
	xp := func() *h.ProfileXP { return must(h.GetProfileXP(a.Profile.ID, conn)) }
	if got := xp(); got.XP != 0 || got.Level != 0 || got.NextLevelXP != 100 {
		t.Fatalf("%+v", got)
	}
	p := testenv.NewPost(t, conn, a, "post")
	other := testenv.NewPost(t, conn, b, "de outra")
	testenv.NewPost(t, conn, a, "comentário", testenv.ReplyTo(other))
	testenv.NewPost(t, conn, a, "repost", testenv.ReplyTo(other), func(p *tables.Post) { p.Type = db_enums.PostTypeRepost })
	must(h.CreatePostLike(&b.Profile, p, db_enums.PostLikeTypeLike, conn))
	must(h.CreatePostLike(&a.Profile, p, db_enums.PostLikeTypeLike, conn)) // voto próprio não conta
	testenv.Follow(t, conn, b, a)
	for _, approved := range []bool{true, true, true, true, false} {
		ok(t, conn.Omit("Sender", "Receiver").Create(&tables.Acknowledgment{SenderID: b.Profile.ID, ReceiverID: a.Profile.ID, IsApproved: approved}).Error)
	}
	got := xp()
	want := map[string]int64{"posts": 10, "comments": 3, "upvotes": 2, "downvotes": 0, "followers": 5, "acknowledgments": 100}
	for k, v := range want {
		if got.Breakdown[k] != v {
			t.Errorf("%s = %d, esperado %d", k, got.Breakdown[k], v)
		}
	}
	if got.XP != 120 || got.Level != 1 || got.LevelXP != 100 || got.NextLevelXP != 300 {
		t.Errorf("%+v", got)
	}
	if h.XPForLevel(0) != 0 || h.XPForLevel(3) != 600 {
		t.Error("XPForLevel")
	}
	// O total nunca fica negativo.
	q := testenv.NewPost(t, conn, b, "y")
	must(h.CreatePostLike(&a.Profile, q, db_enums.PostLikeTypeDislike, conn))
	conn.Delete(&tables.Acknowledgment{}, "true")
	conn.Delete(&tables.ProfileFollow{}, "true")
	conn.Delete(&tables.Post{}, "profile_id = ? AND id <> ?", b.Profile.ID, q.ID)
	if got := must(h.GetProfileXP(b.Profile.ID, conn)); got.XP != 9 || got.Breakdown["downvotes"] != -1 {
		t.Errorf("%+v", got)
	}
}

func TestProfileFeedPutsBestFriendsFirst(t *testing.T) {
	conn := testenv.DB(t)
	me := testenv.NewAccount(t, conn, "eu")
	best := testenv.NewAccount(t, conn, "melhor")
	followed := testenv.NewAccount(t, conn, "seguida")
	testenv.Befriend(t, conn, me, best)
	conn.Model(&tables.ProfileFollow{}).Where("follower_id = ?", me.Profile.ID).Update("is_best_friend", true)
	testenv.Follow(t, conn, me, followed)
	popular := testenv.NewPost(t, conn, followed, "popular")
	fromBest := testenv.NewPost(t, conn, best, "do melhor amigo")
	must(h.CreatePostLike(&me.Profile, popular, db_enums.PostLikeTypeLike, conn))
	got := *must(h.BuildProfileFeedQuery(me.Profile.ID, 10, nil, conn))
	if len(got) != 2 {
		t.Fatalf("%d postagens", len(got))
	}
	if got[0].ID != fromBest.ID {
		testenv.Bug(t, "feed.go usa Order(clause.Expr), que o GORM ignora: a prioridade de melhores amigos e de perfis seguidos sobre comunidades não é aplicada")
	}
}

func TestPollFragmentVisibility(t *testing.T) {
	conn := testenv.DB(t)
	author, viewer := testenv.NewAccount(t, conn, "autora"), testenv.NewAccount(t, conn, "leitora")
	post := testenv.NewPost(t, conn, author, "oi")
	ok(t, conn.Model(&tables.Profile{}).Where("id = ?", author.Profile.ID).Update("is_private", true).Error)
	if fragment, err := h.GetPostFragmentByIdAndProfile(post.ID, post.Fragments[0].ID, viewer.Profile, conn); fragment != nil || err == nil {
		t.Error("fragmento de perfil privado")
	}
}

// A telemetria de permanência (heartbeats) e os sinais de interesse viram afinidade com autores e
// comunidades, e o feed passa a priorizar o que a pessoa mais consome.
func TestProfileFeedUsesAffinity(t *testing.T) {
	conn := testenv.DB(t)
	me := testenv.NewAccount(t, conn, "eu")
	liked := testenv.NewAccount(t, conn, "popular")
	watched := testenv.NewAccount(t, conn, "assistida")
	testenv.Follow(t, conn, me, liked)
	testenv.Follow(t, conn, me, watched)
	popular := testenv.NewPost(t, conn, liked, "popular")
	other := testenv.NewPost(t, conn, watched, "do perfil que a pessoa fica olhando")
	must(h.CreatePostLike(&liked.Profile, popular, db_enums.PostLikeTypeLike, conn))
	for i := 0; i < 30; i++ {
		ok(t, conn.Create(&tables.TelemetryEvent{ProfileID: me.Profile.ID, Event: h.TelemetryHeartbeat,
			TargetType: h.TelemetryProfile, TargetID: watched.Profile.ID, CreatedAt: time.Now().Add(-time.Duration(i) * time.Minute)}).Error)
	}
	aff := must(h.GetAffinity(me.Profile.ID, conn))
	if aff.Authors[watched.Profile.ID] != 1 || aff.Authors[liked.Profile.ID] != 0 {
		t.Fatalf("afinidade inesperada: %+v", aff)
	}
	got := *must(h.BuildProfileFeedQuery(me.Profile.ID, 10, nil, conn))
	if len(got) != 2 || got[0].ID != other.ID {
		t.Errorf("o perfil com mais permanência deveria vir primeiro: %+v", got)
	}
}
