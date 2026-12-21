package db_helpers

import (
	"context"

	"github.com/jackc/pgx/v5"

	"hauz.dev/api/db"
)

// ListenRealtime assina, na conexão dedicada, os canais LISTEN/NOTIFY dos avisos em tempo real.
func ListenRealtime(ctx context.Context, conn *pgx.Conn) error {
	for _, channel := range []string{db.NotificationsChannel, db.CommunitiesChannel, db.PostsChannel} {
		if _, err := conn.Exec(ctx, "LISTEN "+channel); err != nil {
			return err
		}
	}
	return nil
}
