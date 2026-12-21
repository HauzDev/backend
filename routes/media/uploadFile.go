package media_routes_group

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/db"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/media"
	"hauz.dev/api/routes/shared"
)

// POST /media/file?name=main.go: envia o arquivo de código de um fragmento FILE.
func uploadFile(c *gin.Context) {
	name := media.CleanName(c.Query("name"))
	if name == "" {
		shared.Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return
	}
	user, err := shared.AuthUser(c, db.GetReadDB())
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	data, err := shared.ReadUpload(c, user.ID, shared.MaxCodeBytes)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	row, err := shared.SaveCode(c, user.ID, name, data)
	if err != nil {
		shared.FailErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": row.Key, "name": row.Name, "size": row.Size})
}
