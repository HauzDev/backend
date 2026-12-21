package media_routes_group

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/db"
	"hauz.dev/api/extra/media"
	"hauz.dev/api/routes/shared"
)

const videoUnavailable = 1004 // O servidor não tem ffmpeg

// POST /media/video: envia o vídeo (MP4 ou WebM) de um fragmento VIDEO. Sem áudio,
// responde "animated": true (é exibido como GIF).
func uploadVideo(c *gin.Context) {
	user, err := shared.AuthUser(c, db.GetReadDB())
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	data, err := shared.ReadUpload(c, user.ID, shared.MaxPostMediaBytes)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	row, err := shared.SaveVideo(c, user.ID, data)
	if errors.Is(err, media.ErrNoFFmpeg) {
		shared.Fail(c, http.StatusServiceUnavailable, videoUnavailable)
		return
	}
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": row.Key, "format": row.Format, "width": row.Width, "height": row.Height, "size": row.Size, "animated": row.Animated})
}
