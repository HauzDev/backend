// Package user_me_feed_mutes_common reúne o que as rotas de /user/me/feed-mutes compartilham.
package user_me_feed_mutes_common

import (
	_db "hauz.dev/api/db/tables"
)

var FeedMuteKinds = map[string]bool{_db.FeedMuteCommunity: true, _db.FeedMuteChannel: true, _db.FeedMuteProfile: true, _db.FeedMutePost: true}
