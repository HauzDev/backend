package media_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/routes/shared"
)

// POST /media: envia uma imagem ou GIF de postagem. O corpo é o próprio arquivo; o id devolvido vai em "pid"
// de um fragmento IMAGE, em até 24 horas.
func uploadMedia(c *gin.Context) {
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
	row, err := shared.SaveImage(c, user.ID, db_helpers.MediaPost, data, nil)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": row.Key, "width": row.Width, "height": row.Height, "animated": row.Animated})
}
