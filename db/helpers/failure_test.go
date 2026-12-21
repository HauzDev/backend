package db_helpers_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	h "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

var errInjected = errors.New("falha injetada no banco")

// failAt faz a k-ésima consulta seguinte falhar; o retorno diz quantas foram feitas e desfaz a injeção.
func failAt(conn *gorm.DB, k int) func() int {
	n := 0
	hook := func(tx *gorm.DB) {
		// SAVEPOINT e afins são do controle de transação, não consultas da função.
		if sql := tx.Statement.SQL.String(); strings.HasPrefix(sql, "SAVEPOINT") || strings.HasPrefix(sql, "ROLLBACK") {
			return
		}
		n++
		if n == k {
			tx.AddError(errInjected)
		}
	}
	cb := conn.Callback()
	cb.Query().Before("gorm:query").Register("falha", hook)
	cb.Create().Before("gorm:create").Register("falha", hook)
	cb.Update().Before("gorm:update").Register("falha", hook)
	cb.Delete().Before("gorm:delete").Register("falha", hook)
	cb.Raw().Before("gorm:raw").Register("falha", hook)
	cb.Row().Before("gorm:row").Register("falha", hook)
	return func() int {
		cb.Query().Remove("falha")
		cb.Create().Remove("falha")
		cb.Update().Remove("falha")
		cb.Delete().Remove("falha")
		cb.Raw().Remove("falha")
		cb.Row().Remove("falha")
		return n
	}
}

var errRollback = errors.New("desfaz")

// Para cada consulta que cada função faz, uma falha nela precisa aparecer no resultado:
// erro nas que devolvem erro, "não" nas que devolvem bool. Nunca um sucesso silencioso.
func TestDatabaseFailuresAreReported(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")
	b := testenv.NewAccount(t, conn, "bia")
	org := testenv.NewOrg(t, conn, a, "empresa")
	org.Add(t, conn, b, "accepted")
	o := &org.Organization
	c := testenv.NewCommunity(t, conn, a, "com", "")
	testenv.Join(t, conn, c.ID, b)
	testenv.Befriend(t, conn, a, b)
	general := testenv.Channel(t, conn, c.ID, "geral")
	role := testenv.Role(t, conn, c.ID, 27)
	member := must(h.GetCommunityMemberByProfile(c, &b.Profile, conn))
	plain := testenv.NewPost(t, conn, a, "x", testenv.InChannel(general))
	poll := testenv.NewPost(t, conn, a, "", testenv.WithPoll(time.Hour))
	fragment, option := &poll.Fragments[0], &poll.Fragments[0].Options[0]
	event := testenv.NewPost(t, conn, a, "", testenv.WithEvent(10*time.Minute))
	ok(t, conn.Omit("Fragment", "Profile").Create(&tables.EventAttendee{FragmentID: event.Fragments[0].ID, ProfileID: b.Profile.ID}).Error)
	must(h.CreatePostLike(&b.Profile, plain, db_enums.PostLikeTypeLike, conn))
	free := testenv.NewInvite(t, conn, nil, nil)

	yes := func(allowed bool) error {
		if allowed {
			return nil
		}
		return errRollback
	}
	ops := map[string]func(tx *gorm.DB) error{
		"CreateAcc":     func(tx *gorm.DB) error { return second(h.CreateAcc("z@teste.dev", "x", free.Code, tx)) },
		"AccByEmail":    func(tx *gorm.DB) error { return second(h.AccByEmail(a.User.Email, tx)) },
		"EmailUsed":     func(tx *gorm.DB) error { return yes(!h.EmailUsed("livre@teste.dev", tx)) },
		"DeleteAccount": func(tx *gorm.DB) error { return h.DeleteAccount(b.User.ID, tx) },
		"ActorUser": func(tx *gorm.DB) error {
			return second(h.GetProfileFromUserOrOrganizationWithPerm(&a.User, nil, 0, tx))
		},
		"ActorOrg": func(tx *gorm.DB) error {
			return second(h.GetProfileFromUserOrOrganizationWithPerm(&a.User, &o.ID, db_enums.OrganizationRolePermPost, tx))
		},
		"IsBlockedBetween":   func(tx *gorm.DB) error { return second(h.IsBlockedBetween(a.Profile.ID, b.Profile.ID, tx)) },
		"GetCommunityByID":   func(tx *gorm.DB) error { return second(h.GetCommunityByID(c.ID, tx)) },
		"GetCommunityByName": func(tx *gorm.DB) error { return second(h.GetCommunityByName("com", tx)) },
		"SearchCommunities":  func(tx *gorm.DB) error { return second(h.SearchCommunities("com", 5, tx)) },
		"GetProfileCommunities": func(tx *gorm.DB) error {
			return second(h.GetProfileCommunities(&b.Profile, tx))
		},
		"CreateCommunity": func(tx *gorm.DB) error { return second(h.CreateCommunity("nova", &a.Profile, "BASIC", "", tx)) },
		"ListChannels":    func(tx *gorm.DB) error { return second(h.ListCommunityChannels(c, member, tx)) },
		"GetChannel":      func(tx *gorm.DB) error { return second(h.GetCommunityChannelByID(general.ID, c, member, tx)) },
		"GetMember":       func(tx *gorm.DB) error { return second(h.GetCommunityMemberByProfile(c, &b.Profile, tx)) },
		"IsMember":        func(tx *gorm.DB) error { return second(h.DoesProfileAreCommunityMember(c, &b.Profile, tx)) },
		"ListMembers":     func(tx *gorm.DB) error { return second(h.ListCommunityMembers(c, 0, 20, tx)) },
		"CanAccess":       func(tx *gorm.DB) error { return second(h.CanProfileAccessCommunityMetadata(c, &b.Profile, tx)) },
		"Join":            func(tx *gorm.DB) error { return h.JoinCommunity(c, &org.Profile, tx) },
		"Leave":           func(tx *gorm.DB) error { return h.LeaveCommunity(c, &b.Profile, tx) },
		"Outranks": func(tx *gorm.DB) error {
			return second(h.OutranksInCommunity(c, a.Profile.ID, b.Profile.ID, tx))
		},
		"CanInteract": func(tx *gorm.DB) error { return second(h.CanInteractInPostCommunity(plain, b.Profile.ID, tx)) },
		"Restricted":  func(tx *gorm.DB) error { return second(h.ProfileRestrictedInCommunity(c.ID, b.Profile.ID, tx)) },
		"HasPerm": func(tx *gorm.DB) error {
			return yes(h.ProfileHasCommunityPermission(&a.Profile, c, db_enums.CommunityPermManage, tx))
		},
		"CanPost":    func(tx *gorm.DB) error { return yes(h.ProfileCanPostCommunity(&b.Profile, c, tx)) },
		"ListRoles":  func(tx *gorm.DB) error { return second(h.ListCommunityRoles(c, tx)) },
		"GetRole":    func(tx *gorm.DB) error { return second(h.GetCommunityRoleByID(role.ID, c, tx)) },
		"MemberRole": func(tx *gorm.DB) error { return second(h.GetCommunityMemberRole(c, member, &role, tx)) },
		"GiveRole":   func(tx *gorm.DB) error { return h.GiveCommunityRoleToMember(c, member, &role, tx) },
		"ProfileFeed": func(tx *gorm.DB) error {
			return second(h.BuildProfileFeedQuery(b.Profile.ID, 10, nil, tx))
		},
		"CommunityFeed": func(tx *gorm.DB) error { return second(h.BuildCommunityFeed(&b.Profile, c, 0, 10, nil, tx)) },
		"MarkSeen":      func(tx *gorm.DB) error { return h.MarkPostsSeen(b.Profile.ID, []uint64{plain.ID}, tx) },
		"MarkSeenPosts": func(tx *gorm.DB) error { return h.MarkSeenPosts([]tables.Post{*plain}, b.Profile.ID, tx) },
		"InviteValid":   func(tx *gorm.DB) error { return yes(h.InviteValid(free.Code, tx)) },
		"ConsumeInvite": func(tx *gorm.DB) error { return h.ConsumeInvite(free.Code, 999, tx) },
		"GetUserInvite": func(tx *gorm.DB) error { return second(h.GetUserInvite(a.User.ID, tx)) },
		"Notify": func(tx *gorm.DB) error {
			return h.Notify(a.Profile.ID, db_enums.NotificationFollow, &b.Profile.ID, nil, tables.NotificationDetails{}, tx)
		},
		"EventReminders": func(tx *gorm.DB) error { return h.RunEventReminders(tx) },
		"OrgByID":        func(tx *gorm.DB) error { return second(h.GetOrganizationByID(o.ID, tx)) },
		"OrgByProfile":   func(tx *gorm.DB) error { return second(h.GetOrganizationByProfile(org.Profile, tx)) },
		"IsOrgMember":    func(tx *gorm.DB) error { return second(h.IsUserOrganizationMember(&b.User, o, tx)) },
		"OrgMember": func(tx *gorm.DB) error {
			return second(h.GetOrganizationMemberByUserAndOrganization(&b.User, o, tx))
		},
		"OrgUserRoles": func(tx *gorm.DB) error { return second(h.GetOrganizationUserRoles(&a.User, o, tx)) },
		"OrgPerm": func(tx *gorm.DB) error {
			return yes(h.UserHaveOrganizationPerm(&a.User, o, db_enums.OrganizationRolePermPost, tx))
		},
		"ProfileByOrg":   func(tx *gorm.DB) error { return second(h.GetProfileByOrganization(o, tx)) },
		"ProfileByOrgID": func(tx *gorm.DB) error { return second(h.GetProfileByOrganizationID(o.ID, tx)) },
		"OrgByUser":      func(tx *gorm.DB) error { return second(h.GetOrganizationByUser(o.ID, &a.User, tx)) },
		"OrgAllowed": func(tx *gorm.DB) error {
			_, err := h.GetOrgAccess(o.ID, a.User.ID, tx)
			return err
		},
		"LoadWebAuthnUser": func(tx *gorm.DB) error { return second(h.LoadWebAuthnUser(&a.User, tx)) },
		"SecondFactors":    func(tx *gorm.DB) error { return second(h.UserSecondFactors(&a.User, tx)) },
		"CountPasskeys":    func(tx *gorm.DB) error { return second(h.CountUserPasskeys(a.User.ID, tx)) },
		"GetLike":          func(tx *gorm.DB) error { return second(h.GetPostLikeByProfileAndPost(&b.Profile, plain, tx)) },
		"CreateLike": func(tx *gorm.DB) error {
			return second(h.CreatePostLike(&a.Profile, plain, db_enums.PostLikeTypeLike, tx))
		},
		"ModifyLike": func(tx *gorm.DB) error {
			return second(h.ModifyPostLike(&b.Profile, plain, db_enums.PostLikeTypeDislike, tx))
		},
		"DeleteLike": func(tx *gorm.DB) error { return h.DeletePostLike(&b.Profile, plain, tx) },
		"PollOption": func(tx *gorm.DB) error { return second(h.GetPostPollOptionByIdAndPoll(option.ID, fragment, poll, tx)) },
		"PollVote": func(tx *gorm.DB) error {
			return second(h.GetPostPollVoteByProfilePollAndPost(&b.Profile, fragment, poll, tx))
		},
		"CreateVote": func(tx *gorm.DB) error {
			return second(h.CreatePostPollVote(&b.Profile, fragment, poll, option, tx))
		},
		"CreatePost": func(tx *gorm.DB) error {
			return second(createPost(tx, &a.Profile, &a.User, nil, nil, db_enums.PostTypePost, nil))
		},
		"GetPost": func(tx *gorm.DB) error { return second(h.GetPostByIDAndProfile(plain.ID, &b.Profile, tx)) },
		"GetFragment": func(tx *gorm.DB) error {
			return second(h.GetPostFragmentByIdAndProfile(poll.ID, fragment.ID, b.Profile, tx))
		},
		"ProfileByName": func(tx *gorm.DB) error { return second(h.GetProfileByUsername("ana", tx)) },
		"ProfileByID":   func(tx *gorm.DB) error { return second(h.GetProfileByID(a.Profile.ID, tx)) },
		"ProfileByUser": func(tx *gorm.DB) error { return second(h.GetProfileByUser(&a.User, tx)) },
		"UserByProfile": func(tx *gorm.DB) error { return second(h.GetUserByProfile(a.Profile, tx)) },
		"UserByID":      func(tx *gorm.DB) error { return second(h.GetUserByID(a.User.ID, tx)) },
		"IsBanned":      func(tx *gorm.DB) error { return second(h.IsAccountBanned(a.User.ID, tx)) },
		"LoginBlock":    func(tx *gorm.DB) error { return second(h.LoginBlock(a.User.ID, tx)) },
		"Settings":      func(tx *gorm.DB) error { return second(h.GetUserSettings(a.User.ID, tx)) },
		"Follow":        func(tx *gorm.DB) error { return second(h.GetFollow(a.Profile.ID, b.Profile.ID, tx)) },
		"IsFollowing":   func(tx *gorm.DB) error { return second(h.IsFollowing(a.Profile.ID, b.Profile.ID, tx)) },
		"XP":            func(tx *gorm.DB) error { return second(h.GetProfileXP(a.Profile.ID, tx)) },
	}

	// Os feeds degradam de propósito: o que não dá para verificar fica de fora.
	// Lembretes e CreatePost têm teste próprio abaixo.
	tolerant := map[string]bool{"ProfileFeed": true, "CommunityFeed": true, "EventReminders": true, "CreatePost": true}

	for name, op := range ops {
		for k := 1; k <= 200; k++ {
			var result error
			var queries int
			conn.Transaction(func(tx *gorm.DB) error {
				done := failAt(conn, k)
				result = op(tx)
				queries = done()
				return errRollback
			})
			if queries < k {
				break // todas as consultas já foram testadas
			}
			if result == nil && !tolerant[name] {
				t.Logf("SILENCIOSO %s: falha na consulta %d de %d ignorada", name, k, queries)
				t.Fail()
			}
		}
	}
}

func TestEventReminderSurvivesNotificationFailure(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")
	event := testenv.NewPost(t, conn, a, "", testenv.WithEvent(10*time.Minute))
	ok(t, conn.Omit("Fragment", "Profile").Create(&tables.EventAttendee{FragmentID: event.Fragments[0].ID, ProfileID: a.Profile.ID}).Error)

	conn.Callback().Create().Before("gorm:create").Register("falha", func(tx *gorm.DB) { tx.AddError(errInjected) })
	err := h.RunEventReminders(conn)
	conn.Callback().Create().Remove("falha")
	ok(t, err) // a falha só vai para o log

	ok(t, h.RunEventReminders(conn))
	var n int64
	ok(t, conn.Model(&tables.Notification{}).Where("profile_id = ?", a.Profile.ID).Count(&n).Error)
	if n == 0 {
		testenv.Bug(t, "events.go: se Notify falha, o lembrete é marcado como enviado mesmo assim e nunca é reenviado")
	}
}

func TestCreatePostFailsClosedWithoutOrganizationLookup(t *testing.T) {
	conn := testenv.DB(t)
	a := testenv.NewAccount(t, conn, "ana")
	stranger := testenv.NewAccount(t, conn, "estranha")
	org := testenv.NewOrg(t, conn, a, "empresa")

	done := failAt(conn, 1) // a consulta que descobre se o perfil é de organização
	_, err := createPost(conn, &org.Profile, &stranger.User, nil, nil, db_enums.PostTypePost, nil)
	done()
	if err == nil {
		testenv.Bug(t, "posts.go: CreatePost ignora o erro de GetOrganizationByProfile e publica pela organização sem checar permissão")
	}
}
