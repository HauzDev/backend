package routes

import "github.com/gin-gonic/gin"

// noStore proíbe que navegador, proxy ou CDN guardem a resposta: quase tudo aqui depende de quem
// está logado. É o padrão; um handler que puder ser cacheado sobrescreve o cabeçalho.
func noStore(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Referrer-Policy", "no-referrer")
}
