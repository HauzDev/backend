package post_id_polls_fragment_id_routes_group

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

const pollResultsHidden = 1002 // Você ainda não votou e a enquete não acabou

// GET /posts/:id/polls/:fragment-id/votes?organization_id=
// Resultado da enquete. Visível para quem já votou, para o autor e para todos depois que ela acaba.
func listPollVotes(c *gin.Context) {
	postID, ok := shared.ParamID(c, "id", api_errors.InvalidPost)
	if !ok {
		return
	}
	fragmentID, ok := shared.ParamID(c, "fragment-id", 1001)
	if !ok {
		return
	}
	orgID, ok := shared.QueryOrgID(c)
	if !ok {
		return
	}

	var resp gin.H
	err := db.GetReadDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, orgID, db_enums.OrganizationRolePerm(0), tx)
		if err != nil {
			return err
		}

		post, err := db_helpers.GetPostByIDAndProfile(postID, actor.Profile, tx)
		if be := db_helpers.BlockedByAuthorErr(err); be != nil {
			return be
		}
		if err != nil || post == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidPost)
		}
		fragment, err := db_helpers.GetPostFragmentByIdAndProfile(postID, fragmentID, *actor.Profile, tx)
		if err != nil {
			return err
		}
		if fragment == nil || fragment.Type != db_enums.PostFragmentPoll {
			return shared.Err(http.StatusNotFound, 1001)
		}
		vote, err := db_helpers.GetPostPollVoteByProfilePollAndPost(actor.Profile, fragment, post, tx)
		if err != nil {
			return err
		}
		ended := fragment.EndsAt != nil && fragment.EndsAt.Before(time.Now())
		if vote == nil && !ended && post.ProfileID != actor.Profile.ID {
			return shared.Err(http.StatusForbidden, pollResultsHidden)
		}

		var total int64
		options := make([]gin.H, 0, len(fragment.Options))
		for _, o := range fragment.Options {
			var votes int64
			if o.Votes != nil {
				votes = *o.Votes
			}
			total += votes
			options = append(options, gin.H{"id": o.ID, "option": o.Option, "votes": votes})
		}
		var myVote interface{}
		if vote != nil {
			myVote = vote.OptionID
		}
		resp = gin.H{"fragment_id": fragment.ID, "title": fragment.Title, "ended": ended, "ends_at": fragment.EndsAt, "total": total, "my_vote": myVote, "options": options}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, resp)
}
