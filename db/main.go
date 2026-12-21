package db

import (
	"log"
	"os"
	"sync"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	. "hauz.dev/api/db/tables"
)

var db *gorm.DB

var once sync.Once

var openHooks []func(*gorm.DB) error

// OnOpen registra uma função chamada quando o banco for aberto (ex.: callbacks do GORM em db/helpers).
// Só vale antes do primeiro GetDB, então chame de um init().
func OnOpen(hook func(*gorm.DB) error) {
	openHooks = append(openHooks, hook)
}

func GetDB() *gorm.DB {
	once.Do(func() {
		dblogger := logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags),
			logger.Config{
				SlowThreshold:             200 * time.Millisecond,
				LogLevel:                  logger.Warn,
				IgnoreRecordNotFoundError: true,
				Colorful:                  true,
			},
		)
		_db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{Logger: dblogger})
		if err != nil {
			panic(err.Error())
		}
		db = _db
		// Nome da organização agora vive no perfil; remove a coluna legada (NOT NULL) que quebra o INSERT.
		if db.Migrator().HasTable(&Organization{}) && db.Migrator().HasColumn(&Organization{}, "name") {
			if err := db.Migrator().DropColumn(&Organization{}, "name"); err != nil {
				panic(err.Error())
			}
		}
		// Organizações existentes também nascem com as conquistas escondidas: só na criação da coluna.
		hideOrgAchievements := !db.Migrator().HasColumn(&Profile{}, "hide_achievements")
		// Os avisos por e-mail ganharam um toggle cada: quem tinha o geral ligado fica com todos ligados.
		splitEmail := db.Migrator().HasTable(&UserSettings{}) && !db.Migrator().HasColumn(&UserSettings{}, "email_moderation")
		if err := db.AutoMigrate(
			&Profile{},
			&User{},
			&Invite{},
			&NameReservation{},
			&UsernameChange{},
			&Passkey{},
			&Session{},
			&UserOAuth{},
			&ProfileFollow{},
			&Acknowledgment{},
			&GithubIntegration{},
			&UserPunishment{},
			&UserSettings{},
			&TrustedDomain{},
			&RecoveryCode{},
			&AcknowledgmentComment{},
			&Notification{},
			&FeedMute{},

			&Community{},
			&CommunityRole{},
			&CommunityMember{},
			&CommunityMemberRole{},
			&CommunityChannel{},
			&CommunityChannelRolePerm{},
			&CommunityChannelMemberPerm{},
			&CommunityAuditLog{},

			&Organization{},
			&OrganizationRole{},
			&OrganizationMember{},
			&OrganizationOrgMember{},
			&OrganizationMemberRole{},
			&OrganizationAuditLog{},

			&Post{},
			&PostFragment{},
			&PostLike{},
			&ProfilePostHistory{},
			&FeedServed{},
			&PollOption{},
			&PollVote{},
			&EventAttendee{},

			&Report{},
			&PlatformAuditLog{},
			&ProfileBlock{},
			&OrganizationMemberCommunity{},
			&OrganizationAccessPolicy{},
			&OrganizationAccessEntry{},
			&InterestEvent{},
			&TelemetryEvent{},
			&OrganizationRequest{},
			&VerificationRequest{},

			&OAuthApp{},
			&OAuthGrant{},
			&OAuthCode{},
			&OAuthToken{},

			&Media{},

			&ProfilePresence{},
			&ProfileAchievement{},
			&CommunityRuleSet{},
			&CommunityRuleAcceptance{},
			&ChannelSeen{},
			&ProfileBetaFlag{},
			&App{},
			&AppWhitelist{},
			&CommunityApp{},
		); err != nil {
			panic(err.Error())
		}
		if splitEmail {
			if err := db.Exec("UPDATE user_settings SET email_moderation = email_important, email_community_moderation = email_important, email_organization_invites = email_important, email_organization_membership = email_important, email_invites = email_important").Error; err != nil {
				panic(err.Error())
			}
		}
		// Perfis de apps criados antes da coluna is_app (idempotente).
		if err := db.Exec("UPDATE profiles SET is_app = true WHERE NOT is_app AND id IN (SELECT profile_id FROM apps)").Error; err != nil {
			panic(err.Error())
		}
		if hideOrgAchievements {
			if err := db.Exec("UPDATE profiles SET hide_achievements = true WHERE id IN (SELECT profile_id FROM organizations)").Error; err != nil {
				panic(err.Error())
			}
		}
		// O selo de comunidade era um sim/não; quem já tinha vira comunidade oficial.
		if db.Migrator().HasColumn(&Community{}, "verified") {
			if err := db.Transaction(func(tx *gorm.DB) error {
				if err := tx.Exec("UPDATE communities SET verification = 'ORGANIZATION' WHERE verified").Error; err != nil {
					return err
				}
				return tx.Migrator().DropColumn(&Community{}, "verified")
			}); err != nil {
				panic(err.Error())
			}
		}
		if err := runAllRaw(db); err != nil {
			panic(err.Error())
		}
		for _, hook := range openHooks {
			if err := hook(db); err != nil {
				panic(err.Error())
			}
		}
	})

	return db
}

func GetReadDB() *gorm.DB {
	return GetDB()
}
func GetWriteDB() *gorm.DB {
	return GetDB()
}
