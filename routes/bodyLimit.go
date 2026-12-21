package routes

import (
	"net/http"
	"strings"

	"hauz.dev/api/routes/shared"
)

// O maior corpo aceito fora dos envios é o do webhook do GitHub (5 MiB).
const maxRequestBytes = 6 << 20

// uploadRoutes têm como corpo o arquivo, com limite próprio conferido na rota.
var uploadRoutes = map[string]bool{
	"/api/v1/media":                    true,
	"/api/v1/media/video":              true,
	"/api/v1/media/file":               true,
	"/api/v1/user/profile/avatar":      true,
	"/api/v1/user/profile/banner":      true,
	"/api/v1/communities/:name/avatar": true,
	"/api/v1/communities/:name/banner": true,
}

// LimitBodies corta corpos grandes demais antes de qualquer rota.
func LimitBodies(next http.Handler) http.Handler {
	normal := http.MaxBytesHandler(next, maxRequestBytes)
	uploads := http.MaxBytesHandler(next, shared.MaxPostMediaBytes+1)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		upload := r.Method == http.MethodPost && uploadRoutes[path]
		if r.Method == http.MethodPut && (strings.HasSuffix(path, "/avatar") || strings.HasSuffix(path, "/banner")) {
			upload = true
		}
		if upload {
			uploads.ServeHTTP(w, r)
			return
		}
		normal.ServeHTTP(w, r)
	})
}
