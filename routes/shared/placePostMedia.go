package shared

import (
	"context"
	"errors"
	"io"
	"log"
	"time"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	_db "hauz.dev/api/db/tables"
	"hauz.dev/api/extra/media"
)

// PlacePostMedia move os arquivos das postagens de posts/pending para posts/<id>. Chame depois do
// commit. Uma falha só é registrada: o arquivo continua valendo na pasta provisória.
func PlacePostMedia(ctx context.Context, postIDs ...uint64) {
	// A postagem já foi gravada: desconectar não interrompe a mudança.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
	defer cancel()
	list, err := db_helpers.ListPendingPostMedia(postIDs, db.GetWriteDB())
	if err != nil {
		log.Println("mídia: falha ao listar arquivos a mover:", err)
		return
	}
	for _, row := range list {
		if err := movePostMedia(ctx, row); err != nil {
			log.Println("mídia: falha ao mover arquivo de postagem:", err)
		}
	}
}

// movePostMedia copia, grava a pasta nova e só então apaga a antiga.
func movePostMedia(ctx context.Context, row _db.Media) error {
	dir := db_helpers.PostMediaDir(*row.PostID, row.Key)
	// Um arquivo de postagem tem só o "full".
	file := "full." + row.Format
	body, _, err := media.Default.Get(ctx, media.FileName(row.Dir(), file))
	if err != nil {
		return err
	}
	data, err := io.ReadAll(body)
	if err = errors.Join(err, body.Close()); err != nil {
		return err
	}
	if err := media.Default.Put(ctx, media.FileName(dir, file), data); err != nil {
		return err
	}
	if err := db_helpers.SetMediaPath(row.Key, dir, db.GetWriteDB()); err != nil {
		return errors.Join(err, media.Remove(dir))
	}
	return media.Remove(row.Dir())
}
