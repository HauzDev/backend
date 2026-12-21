package routes

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestEveryRouteHasARateLimit(t *testing.T) {
	r := gin.New()
	RegisterRoutes(r)
	registered := map[string]bool{}
	for _, route := range r.Routes() {
		key := route.Method + " " + strings.TrimPrefix(route.Path, rateLimits.Prefix)
		registered[key] = true
		if _, ok := rateLimits.Routes[key]; !ok {
			t.Errorf("sem limite próprio: %s", key)
		}
	}
	for key, rule := range rateLimits.Routes {
		if !registered[key] {
			t.Errorf("limite para rota inexistente: %s", key)
		}
		if len(rule.Limits) == 0 {
			t.Errorf("regra vazia: %s", key)
		}
		for _, l := range rule.Limits {
			if l.Requests <= 0 || l.Window <= 0 {
				t.Errorf("limite inválido em %s", key)
			}
		}
	}
}
