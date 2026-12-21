package user_me

import (
	"github.com/gin-gonic/gin"
	user_me_apps "hauz.dev/api/routes/user/me/apps"
	user_me_feed_mutes "hauz.dev/api/routes/user/me/feed-mutes"
	user_me_invites "hauz.dev/api/routes/user/me/invites"
	user_me_notifications "hauz.dev/api/routes/user/me/notifications"
	user_me_passkey "hauz.dev/api/routes/user/me/passkey"
	user_me_trusted_domains "hauz.dev/api/routes/user/me/trusted-domains"

	user_me_otp "hauz.dev/api/routes/user/me/otp"
	user_me_passkeys "hauz.dev/api/routes/user/me/passkeys"
)

const (
	wrongPassword = 1001
	emailInUse    = 1002
	weakPassword  = 1002
)

func MeR(r *gin.RouterGroup) {
	me := r.Group("/me")

	me.GET("", getMe)
	me.GET("/flags", getFlags)
	me.DELETE("", deleteAccount)
	me.POST("/terms", acceptTerms)
	me.PATCH("/language", patchLanguage)
	me.PATCH("/privacy", patchPrivacy)
	me.PATCH("/email", patchEmail)
	me.PATCH("/password", patchPassword)
	me.GET("/status", getStatus)
	me.PUT("/status", putStatus)
	me.GET("/interests", getInterests)
	me.DELETE("/interests", clearInterests)

	user_me_apps.AppsR(me)
	user_me_invites.InvitesR(me)
	user_me_trusted_domains.TrustedDomainsR(me)
	user_me_notifications.NotificationsR(me)
	user_me_feed_mutes.FeedMutesR(me)
	user_me_otp.OtpR(me)
	user_me_passkeys.PasskeysR(me)
	user_me_passkey.PasskeyR(me)
}
