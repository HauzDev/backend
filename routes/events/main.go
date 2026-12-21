package events_routes_group

import (
	"github.com/gin-gonic/gin"

	events_id "hauz.dev/api/routes/events/id"
)

// EventsR monta /events. Criar um evento é POST /communities/:name/events.
func EventsR(r *gin.RouterGroup) {
	events_id.EventsIDR(r.Group("/events"))
}
