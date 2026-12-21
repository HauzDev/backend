package profiles_username_acknowledgments_id_route_group

import (
	"net/http"
	"time"

	profiles_username_common "hauz.dev/api/routes/profiles/username/common"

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

type ackCommentBody struct {
	extra.OptionalOrg
	Content string `json:"content" binding:"required"`
}

// POST /profiles/:username/acknowledgments/:id/comment
// Comenta em um reconhecimento aprovado. Quem comenta precisa ser amigo do perfil que recebeu
// (o próprio perfil também pode comentar).
func commentAcknowledgment(c *gin.Context) {
	var body ackCommentBody
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	content, valid := profiles_username_common.ValidAckText(body.Content)
	if !valid {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	ackID, ok := shared.ParamID(c, "id", profiles_username_common.AckNotFound)
	if !ok {
		return
	}
	username := c.Param("username")

	var comment tables.AcknowledgmentComment
	err := db.GetWriteDB().Transaction(func(tx *gorm.DB) error {
		user, err := db_helpers.GetAuthedUserFromContext(c, tx)
		if err != nil {
			return err
		}
		if user == nil || user.ID == 0 {
			return shared.Err(http.StatusUnauthorized, api_errors.NeedsLogin)
		}
		actor, err := db_helpers.GetProfileFromUserOrOrganizationWithPerm(user, body.OrganizationID, db_enums.OrganizationRolePermAcknowledgmentsSend, tx)
		if err != nil {
			return err
		}
		target, err := db_helpers.GetProfileByUsername(username, tx)
		if err != nil {
			return err
		}
		if target == nil {
			return shared.Err(http.StatusNotFound, profiles_username_common.ProfileNotFound)
		}

		ackP, err := db_helpers.GetApprovedAcknowledgment(ackID, target.ID, tx)
		if err != nil {
			return err
		}
		ack := *ackP
		if ack.ID == 0 {
			return shared.Err(http.StatusNotFound, profiles_username_common.AckNotFound)
		}
		if actor.Profile.ID != target.ID {
			friends, err := db_helpers.AreFriends(actor.Profile.ID, target.ID, tx)
			if err != nil {
				return err
			}
			allowed, err := db_helpers.AudienceAllows(target, actor.Profile.ID, target.AcknowledgmentCommentsFrom, tx)
			if err != nil {
				return err
			}
			if !friends || !allowed {
				return shared.Err(http.StatusForbidden, profiles_username_common.AckNotAllowed)
			}
		}

		comment = tables.AcknowledgmentComment{AcknowledgmentID: ack.ID, AuthorID: actor.Profile.ID, Content: content, CreatedAt: time.Now()}
		if err := db_helpers.CreateAcknowledgmentComment(&comment, tx); err != nil {
			return err
		}
		comment.Author = actor.Profile
		details := tables.NotificationDetails{AcknowledgmentID: &ack.ID, CommentID: &comment.ID}
		db_helpers.TryNotify(ack.ReceiverID, db_enums.NotificationAcknowledgmentComment, &actor.Profile.ID, nil, details, tx)
		if ack.SenderID != ack.ReceiverID {
			db_helpers.TryNotify(ack.SenderID, db_enums.NotificationAcknowledgmentComment, &actor.Profile.ID, nil, details, tx)
		}
		return nil
	})
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, comment)
}
