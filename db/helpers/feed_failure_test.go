package db_helpers_test

import (
	"testing"

	"gorm.io/gorm"

	h "hauz.dev/api/db/helpers"
	tables "hauz.dev/api/db/tables"
	"hauz.dev/api/internal/testenv"
)

// Com o banco falhando no meio, um feed pode dar erro ou vir menor, mas nunca
// mostrar uma postagem que não mostraria normalmente (bloqueio, perfil privado).
func TestFeedsNeverLeakOnDatabaseFailure(t *testing.T) {
	conn := testenv.DB(t)
	me := testenv.NewAccount(t, conn, "eu")
	followed := testenv.NewAccount(t, conn, "seguida")
	blocked := testenv.NewAccount(t, conn, "bloqueada")
	c := testenv.NewCommunity(t, conn, followed, "com", "")
	testenv.Join(t, conn, c.ID, me)
	testenv.Join(t, conn, c.ID, blocked)
	general := testenv.Channel(t, conn, c.ID, "geral")
	testenv.Follow(t, conn, me, followed)
	testenv.Block(t, conn, me, blocked)
	testenv.NewPost(t, conn, followed, "visível")
	testenv.NewPost(t, conn, followed, "na comunidade", testenv.InChannel(general))
	hidden := testenv.NewPost(t, conn, blocked, "bloqueada", testenv.InChannel(general))

	feeds := map[string]func(tx *gorm.DB) (*[]tables.Post, error){
		"perfil": func(tx *gorm.DB) (*[]tables.Post, error) { return h.BuildProfileFeedQuery(me.Profile.ID, 10, nil, tx) },
		"comunidade": func(tx *gorm.DB) (*[]tables.Post, error) {
			return h.BuildCommunityFeed(&me.Profile, c, 0, 10, nil, tx)
		},
	}
	for name, feed := range feeds {
		for k := 1; k <= 200; k++ {
			var posts *[]tables.Post
			var err error
			var queries int
			conn.Transaction(func(tx *gorm.DB) error {
				// Sem as marcas de "visto", cada rodada parte do mesmo estado.
				done := failAt(conn, k)
				posts, err = feed(tx)
				queries = done()
				return errRollback
			})
			if err == nil && posts != nil {
				for _, p := range *posts {
					if p.ID == hidden.ID {
						t.Errorf("%s: falha na consulta %d de %d mostrou postagem de perfil bloqueado", name, k, queries)
					}
				}
			}
			if queries < k {
				break
			}
		}
	}
}
