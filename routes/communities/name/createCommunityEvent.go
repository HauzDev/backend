package communities_name_routes_group

import (
	"net/http"
	"strings"
	"time"

	events_common "hauz.dev/api/routes/events/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"hauz.dev/api/db"
	db_enums "hauz.dev/api/db/enums"
	db_helpers "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/routes/shared"
)

type createEventBody struct {
	extra.OptionalOrg
	Title     string     `json:"title"`
	Content   string     `json:"content"` // Descrição, opcional
	StartsAt  *time.Time `json:"starts_at"`
	Location  string     `json:"location"`
	ChannelID *uint64    `json:"channel_id"`
}

// CreateCommunityEvent responde POST /communities/:name/events.
// Exige "Gerenciar eventos" na comunidade (e a permissão Postar, se for como organização).
func createCommunityEvent(c *gin.Context) {
	name := strings.TrimSpace(c.Param("name"))
	var body createEventBody
	if c.ShouldBindJSON(&body) != nil || !extra.ValidateCommunityName(name) || body.StartsAt == nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	title, content, location := strings.TrimSpace(body.Title), strings.TrimSpace(body.Content), strings.TrimSpace(body.Location)
	startsAt := body.StartsAt.UTC()
	if events_common.ValidateEventFields(title, content, startsAt, location) != nil {
		shared.Fail(c, http.StatusBadRequest, events_common.EventInvalidData)
		return
	}

	var post *tables.Post
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePermPost, tx)
		if err != nil {
			return err
		}

		community, err := db_helpers.GetCommunityByName(name, tx)
		if err != nil {
			return err
		}
		if community == nil {
			return shared.Err(http.StatusNotFound, api_errors.InvalidCommunity)
		}
		if err := events_common.RequireEventPerm(community.ID, actor.Profile, tx); err != nil {
			return err
		}

		// O canal é opcional: só serve para anunciar o evento (repost) nele.
		var channel *tables.CommunityChannel
		if body.ChannelID != nil {
			member, err := db_helpers.ViewerMember(community, actor.Profile, tx)
			if err != nil {
				return err
			}
			channel, err = db_helpers.GetCommunityChannelByID(*body.ChannelID, community, member, tx)
			if err != nil {
				return err
			}
			if channel == nil || channel.Type != db_enums.CommunityChannelTypeForum {
				return shared.Err(http.StatusBadRequest, events_common.EventInvalidData)
			}
			if !db_helpers.ProfileHasPermissionCommunity(channel.Permissions, db_enums.CommunityPermPost) {
				return shared.Err(http.StatusForbidden, api_errors.NoCommunityPerm)
			}
		}
		// Sem canal valem só as regras da comunidade.
		var channelID uint64
		if channel != nil {
			channelID = channel.ID
		}
		pending, err := db_helpers.RulesPending(community.ID, channelID, actor.Profile.ID, tx)
		if err != nil {
			return err
		}
		if pending {
			return shared.Err(http.StatusForbidden, events_common.EventRulesPending)
		}

		fragments := []tables.PostFragment{{
			Type: db_enums.PostFragmentEvent, Title: title, Content: content, StartsAt: &startsAt, Location: location,
		}}
		if channel != nil {
			fragments[0].AnnounceChannelID = &channel.ID
		}
		post, err = db_helpers.CreatePost(fragments, actor.Profile, user, community, nil, nil, db_enums.PostTypeEvent, nil, tx)
		if err != nil {
			return err
		}
		if channel != nil {
			if _, err := db_helpers.CreatePost(nil, actor.Profile, user, community, channel, nil, db_enums.PostTypeRepost, &post.ID, tx); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"post": post})
}
