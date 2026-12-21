package testenv

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
)

var seq atomic.Uint64

// Account é uma conta de teste com perfil, convite usado e uma sessão aberta.
type Account struct {
	User    tables.User
	Profile tables.Profile
	Session tables.Session
	Token   string // valor do cookie "token"
}

// Name é o username do perfil.
func (a *Account) Name() string { return a.Profile.Username }

// NewProfile cria um perfil solto.
func NewProfile(t testing.TB, conn *gorm.DB, username string) tables.Profile {
	t.Helper()
	p := tables.Profile{Username: username, LcUsername: strings.ToLower(username)}
	must(t, conn.Create(&p).Error)
	must(t, conn.First(&p, "id = ?", p.ID).Error) // carrega os valores padrão
	return p
}

// NewAccount cria uma conta completa. username vazio gera um.
func NewAccount(t testing.TB, conn *gorm.DB, username string) *Account {
	t.Helper()
	n := seq.Add(1)
	if username == "" {
		username = fmt.Sprintf("user%d", n)
	}
	a := &Account{Profile: NewProfile(t, conn, username)}
	a.User = tables.User{Email: strings.ToLower(username) + "@teste.dev", Password: FastHash(Password), ProfileID: &a.Profile.ID, EmailVerified: true, TermsVersion: tables.CurrentTermsVersion}
	must(t, conn.Create(&a.User).Error)
	must(t, conn.First(&a.User, "id = ?", a.User.ID).Error)
	NewInvite(t, conn, nil, &a.User.ID)
	a.Session, a.Token = NewSession(t, conn, a.User.ID, nil)
	return a
}

// NewInvite cria um convite, opcionalmente com dono e já usado.
func NewInvite(t testing.TB, conn *gorm.DB, owner, usedBy *uint64) tables.Invite {
	t.Helper()
	inv := tables.Invite{Code: fmt.Sprintf("convite-%d", seq.Add(1)), OwnedByID: owner, UsedByID: usedBy}
	must(t, conn.Create(&inv).Error)
	return inv
}

// NewSession abre uma sessão válida e devolve o valor do cookie.
func NewSession(t testing.TB, conn *gorm.DB, userID uint64, passkeyID *uint64) (tables.Session, string) {
	t.Helper()
	secret := fmt.Sprintf("segredo-%d", seq.Add(1))
	s := tables.Session{UserID: userID, PasskeyID: passkeyID, Token: extra.Sha256(secret), ExpiresAt: time.Now().Add(time.Hour), LastUsed: time.Now(), CreatedAt: time.Now(), UserAgent: "teste", SessionIP: "127.0.0.1"}
	must(t, conn.Omit("User", "Passkey").Create(&s).Error)
	return s, extra.GetSessionToken(userID, s.ID, secret)
}

// NewCommunity cria uma comunidade (preset BASIC) do dono informado.
func NewCommunity(t testing.TB, conn *gorm.DB, owner *Account, name string, visibility db_enums.CommunityVisibilityType) *tables.Community {
	t.Helper()
	var community *tables.Community
	must(t, conn.Transaction(func(tx *gorm.DB) error {
		var err error
		community, err = db_helpers.CreateCommunity(name, &owner.Profile, db_enums.CommunityCreationPresetBasic, "", tx)
		return err
	}))
	if visibility != "" && visibility != community.Visibility {
		must(t, conn.Model(&tables.Community{}).Where("id = ?", community.ID).Update("visibility", visibility).Error)
		community.Visibility = visibility
	}
	return community
}

// Channel acha um canal da comunidade pelo nome.
func Channel(t testing.TB, conn *gorm.DB, communityID uint64, name string) tables.CommunityChannel {
	t.Helper()
	var ch tables.CommunityChannel
	must(t, conn.First(&ch, "community_id = ? AND name = ?", communityID, name).Error)
	return ch
}

// Role acha um cargo da comunidade pela posição.
func Role(t testing.TB, conn *gorm.DB, communityID uint64, position int) tables.CommunityRole {
	t.Helper()
	var r tables.CommunityRole
	must(t, conn.First(&r, "community_id = ? AND position = ?", communityID, position).Error)
	return r
}

// Join coloca a conta como membro ativo, com os cargos informados.
func Join(t testing.TB, conn *gorm.DB, communityID uint64, a *Account, roles ...tables.CommunityRole) {
	t.Helper()
	m := tables.CommunityMember{CommunityID: communityID, ProfileID: a.Profile.ID, Status: db_enums.CommunityMemberStatusTypeActive}
	must(t, conn.Omit("Community", "Profile", "Roles").Create(&m).Error)
	for _, r := range roles {
		link := tables.CommunityMemberRole{CommunityID: communityID, ProfileID: a.Profile.ID, CommunityRoleID: r.ID}
		must(t, conn.Omit("Community", "Profile", "CommunityRole").Create(&link).Error)
	}
}

// Follow cria um seguimento aceito.
func Follow(t testing.TB, conn *gorm.DB, follower, following *Account) {
	t.Helper()
	f := tables.ProfileFollow{FollowerID: follower.Profile.ID, FollowingID: following.Profile.ID, Status: "accepted"}
	must(t, conn.Omit("Follower", "Following").Create(&f).Error)
}

// Befriend faz os dois se seguirem.
func Befriend(t testing.TB, conn *gorm.DB, a, b *Account) {
	t.Helper()
	Follow(t, conn, a, b)
	Follow(t, conn, b, a)
}

// Block registra um bloqueio.
func Block(t testing.TB, conn *gorm.DB, blocker, blocked *Account) {
	t.Helper()
	must(t, conn.Omit("Blocker", "Blocked").Create(&tables.ProfileBlock{BlockerID: blocker.Profile.ID, BlockedID: blocked.Profile.ID, CreatedAt: time.Now()}).Error)
}

// NewPost cria uma postagem de texto do autor.
func NewPost(t testing.TB, conn *gorm.DB, author *Account, text string, opts ...func(*tables.Post)) *tables.Post {
	t.Helper()
	p := &tables.Post{ProfileID: author.Profile.ID, Type: db_enums.PostTypePost, Fragments: []tables.PostFragment{{Type: db_enums.PostFragmentText, Content: text}}}
	for _, o := range opts {
		o(p)
	}
	must(t, conn.Omit("Profile", "Community", "CommunityChannel", "Parent", "OrgUser").Create(p).Error)
	return p
}

// InChannel põe a postagem num canal de comunidade.
func InChannel(ch tables.CommunityChannel) func(*tables.Post) {
	return func(p *tables.Post) { p.CommunityID, p.CommunityChannelID = &ch.CommunityID, &ch.ID }
}

// ReplyTo transforma a postagem em comentário.
func ReplyTo(parent *tables.Post) func(*tables.Post) {
	return func(p *tables.Post) { p.ParentID = &parent.ID }
}

// WithPoll troca o conteúdo por uma enquete de duas opções que acaba em endsIn.
func WithPoll(endsIn time.Duration) func(*tables.Post) {
	return func(p *tables.Post) {
		end := time.Now().Add(endsIn)
		p.Fragments = []tables.PostFragment{{Type: db_enums.PostFragmentPoll, Title: "Qual?", EndsAt: &end, Options: []tables.PollOption{{Option: "a"}, {Option: "b"}}}}
	}
}

// WithEvent troca o conteúdo por um evento que começa em startsIn.
func WithEvent(startsIn time.Duration) func(*tables.Post) {
	return func(p *tables.Post) {
		start := time.Now().Add(startsIn)
		p.Type = db_enums.PostTypeEvent
		p.Fragments = []tables.PostFragment{{Type: db_enums.PostFragmentEvent, Title: "Encontro", Content: "desc", Location: "online", StartsAt: &start}}
	}
}

// Org é uma organização de teste com cargos Owner (0), Manager (10) e Member (255).
type Org struct {
	Organization           tables.Organization
	Profile                tables.Profile
	Owner, Manager, Member tables.OrganizationRole
}

// NewOrg cria a organização com owner como dono.
func NewOrg(t testing.TB, conn *gorm.DB, owner *Account, username string) *Org {
	t.Helper()
	o := &Org{Profile: NewProfile(t, conn, username)}
	o.Organization = tables.Organization{ProfileID: o.Profile.ID}
	must(t, conn.Omit("Profile").Create(&o.Organization).Error)
	role := func(name string, pos uint8, perms db_enums.OrganizationRolePerm) tables.OrganizationRole {
		r := tables.OrganizationRole{OrganizationID: o.Organization.ID, Name: name, Position: pos, Permissions: uint64(perms)}
		must(t, conn.Omit("Organization").Create(&r).Error)
		return r
	}
	o.Owner = role("Owner", 0, db_enums.OrganizationRolePermAdmin)
	o.Manager = role("Manager", 10, db_enums.OrganizationRolePermManageMembers|db_enums.OrganizationRolePermManageRoles|db_enums.OrganizationRolePermPost)
	o.Member = role("Member", 255, 0)
	o.Add(t, conn, owner, "accepted", o.Owner)
	return o
}

// Add inclui a conta na organização com o status e os cargos dados.
func (o *Org) Add(t testing.TB, conn *gorm.DB, a *Account, status string, roles ...tables.OrganizationRole) {
	t.Helper()
	m := tables.OrganizationMember{OrganizationID: o.Organization.ID, UserID: a.User.ID, Status: status, CreatedAt: time.Now()}
	must(t, conn.Omit("Organization", "User", "Roles").Create(&m).Error)
	for _, r := range roles {
		link := tables.OrganizationMemberRole{OrganizationID: o.Organization.ID, MemberID: a.User.ID, OrganizationRoleID: r.ID}
		must(t, conn.Omit("Organization", "Member", "OrganizationRole").Create(&link).Error)
	}
}
