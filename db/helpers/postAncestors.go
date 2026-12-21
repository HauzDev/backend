package db_helpers

import (
	"gorm.io/gorm"

	db_enums "hauz.dev/api/db/enums"
	_db "hauz.dev/api/db/tables"
)

// maxPostAncestors limita a subida numa conversa muito longa; ficam os mais próximos da postagem.
const maxPostAncestors = 100

// AttachAncestors encadeia em "parent" as postagens acima do comentário, até a raiz. A que quem vê
// não pode ver (apagada, removida, bloqueio, privada) vai só com o ID e Unavailable.
// Repost e citação têm parent_id, mas não são comentários: a subida para neles.
func AttachAncestors(post *_db.Post, profile *_db.Profile, db *gorm.DB) error {
	current := post
	for depth := 0; depth < maxPostAncestors && current.ParentID != nil &&
		current.Type != db_enums.PostTypeRepost && current.Type != db_enums.PostTypeQuote; depth++ {
		var row _db.Post
		// Sem filtrar apagadas: a conversa continua acima de uma postagem indisponível.
		err := db.Select("id", "parent_id", "type").Where("id = ?", *current.ParentID).Limit(1).Find(&row).Error
		if err != nil || row.ID == 0 {
			return err
		}
		// Falha de visibilidade vira item indisponível, sem expor o conteúdo.
		parent, err := GetPostByIDAndProfile(row.ID, profile, db)
		if err != nil {
			parent = &_db.Post{TableID: row.TableID, ParentID: row.ParentID, Type: row.Type, Unavailable: true}
		}
		current.Original = parent
		current = parent
	}
	return nil
}

// AttachCommentAncestors abre, em cada comentário da lista, a conversa até a postagem inicial.
func AttachCommentAncestors(posts []_db.Post, profile *_db.Profile, db *gorm.DB) error {
	for i := range posts {
		if posts[i].Type != db_enums.PostTypePost || posts[i].ParentID == nil {
			continue
		}
		if err := AttachAncestors(&posts[i], profile, db); err != nil {
			return err
		}
	}
	return nil
}
