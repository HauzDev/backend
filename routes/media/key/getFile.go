package media_key_routes_group

import (
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra/media"
)

var keyPattern = regexp.MustCompile(`^[A-Za-z0-9]{32}$`)

// GET /api/media/:key/:file. Com R2_PUBLIC_URL (domínio público do bucket), redireciona para lá;
// sem, a API repassa o arquivo. Código é sempre repassado: o frontend o lê com fetch, que o bucket
// sem CORS recusaria.
func getFile(c *gin.Context) {
	key, file := c.Param("key"), c.Param("file")
	if !keyPattern.MatchString(key) || !slices.Contains(media.Files, file) {
		c.Status(http.StatusNotFound)
		return
	}
	row, err := db_helpers.GetMedia(key, db.GetReadDB())
	if err != nil {
		log.Println("mídia: falha ao consultar o envio:", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	if row == nil {
		c.Status(http.StatusNotFound)
		return
	}
	name := media.FileName(row.Dir(), file)
	if public := os.Getenv("R2_PUBLIC_URL"); public != "" && path.Ext(file) != ".txt" {
		cache := "public, max-age=3600"
		// O endereço muda quando a postagem é criada.
		if db_helpers.IsPendingMediaDir(row.Dir()) {
			cache = "no-store"
		}
		c.Header("Cache-Control", cache)
		c.Redirect(http.StatusFound, strings.TrimRight(public, "/")+"/"+name)
		return
	}
	body, size, err := media.Default.Get(c.Request.Context(), name)
	if errors.Is(err, media.ErrNotFound) {
		c.Status(http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println("mídia: falha ao ler do R2:", err)
		c.Status(http.StatusBadGateway)
		return
	}
	defer body.Close()
	contentType := media.ContentTypes[path.Ext(file)]
	c.Header("Cache-Control", media.CacheControl)
	// ServeContent atende pedidos de trechos, que o player de vídeo usa.
	if seeker, ok := body.(io.ReadSeeker); ok {
		c.Header("Content-Type", contentType)
		http.ServeContent(c.Writer, c.Request, "", time.Time{}, seeker)
		return
	}
	c.DataFromReader(http.StatusOK, size, contentType, body, nil)
}
