package db_helpers

import (
	"regexp"
	"strings"

	"gorm.io/gorm"

	_db "hauz.dev/api/db/tables"
)

// maxExcerpt é o tamanho do trecho que acompanha um aviso, em caracteres.
const maxExcerpt = 140

var (
	markdownLink   = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	markdownPrefix = regexp.MustCompile("(?m)^[ \t]*(?:#{1,6}[ \t]+|>[ \t]?|[-*+][ \t]+|```[A-Za-z0-9]*)")
	markdownMarks  = strings.NewReplacer("**", "", "__", "", "~~", "", "`", "")
)

// excerpt reduz um texto em markdown a uma linha curta.
func excerpt(text string) string {
	text = markdownLink.ReplaceAllString(text, "$1")
	text = markdownMarks.Replace(markdownPrefix.ReplaceAllString(text, ""))
	runes := []rune(strings.Join(strings.Fields(text), " "))
	if len(runes) <= maxExcerpt {
		return string(runes)
	}
	return strings.TrimSpace(string(runes[:maxExcerpt-1])) + "…"
}

// postExcerpt devolve o começo da postagem, só se o destinatário puder vê-la agora. A removida pela
// moderação continua visível ao próprio autor, para ele saber de qual se trata.
func postExcerpt(postID, recipientID uint64, tx *gorm.DB) (string, error) {
	var post _db.Post
	err := tx.Preload("Fragments", func(q *gorm.DB) *gorm.DB { return q.Order("id") }).
		Where("id = ?", postID).Limit(1).Find(&post).Error
	if err != nil || post.ID == 0 {
		return "", err
	}
	removedOwn := post.ProfileID == recipientID && post.RemovedBy != ""
	viewer := &_db.Profile{HiddenTableID: _db.HiddenTableID{ID: recipientID}}
	if !removedOwn && (post.Deleted || !ProfileCanSeePost(&post, viewer, tx)) {
		return "", nil
	}
	if text := excerpt(post.Title); text != "" {
		return text, nil
	}
	for _, f := range post.Fragments {
		text := f.Content
		if f.Title != "" {
			text = f.Title
		}
		if text = excerpt(text); text != "" {
			return text, nil
		}
	}
	return "", nil
}

// acknowledgmentExcerpt devolve o comentário avisado ou a mensagem do reconhecimento.
func acknowledgmentExcerpt(n *_db.Notification, tx *gorm.DB) (string, error) {
	if n.ActorID != nil {
		if blocked, err := IsBlockedBetween(*n.ActorID, n.ProfileID, tx); err != nil || blocked {
			return "", err
		}
	}
	if n.CommentID != nil {
		var comment _db.AcknowledgmentComment
		err := tx.Where("id = ?", *n.CommentID).Limit(1).Find(&comment).Error
		return excerpt(comment.Content), err
	}
	var ack _db.Acknowledgment
	err := tx.Where("id = ?", *n.AcknowledgmentID).Limit(1).Find(&ack).Error
	return excerpt(ack.Message), err
}

// AttachNotificationContext preenche o que é lido na hora, em vez de gravado no aviso: o trecho do
// conteúdo (que some se ele for apagado ou deixar de ser visível) e o username atual da organização.
func AttachNotificationContext(list []*_db.Notification, data *gorm.DB) error {
	tx := getReadDB(data)
	posts := map[uint64]string{}
	organizations := map[uint64]string{}
	for _, n := range list {
		var err error
		switch {
		case n.PostID != nil:
			text, seen := posts[*n.PostID]
			if !seen {
				if text, err = postExcerpt(*n.PostID, n.ProfileID, tx); err != nil {
					return err
				}
				posts[*n.PostID] = text
			}
			n.Excerpt = text
		case n.AcknowledgmentID != nil:
			if n.Excerpt, err = acknowledgmentExcerpt(n, tx); err != nil {
				return err
			}
		}
		if n.OrganizationID == nil {
			continue
		}
		name, seen := organizations[*n.OrganizationID]
		if !seen {
			err = tx.Model(&_db.Profile{}).
				Where("id = (?)", tx.Model(&_db.Organization{}).Select("profile_id").Where("id = ?", *n.OrganizationID)).
				Limit(1).Pluck("username", &name).Error
			if err != nil {
				return err
			}
			organizations[*n.OrganizationID] = name
		}
		n.Organization = name
	}
	return nil
}
