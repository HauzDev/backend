package telemetry_routes_group

import "github.com/gin-gonic/gin"

// TelemetryR monta /telemetry: sinais de interesse enviados pelo cliente.
func TelemetryR(r *gin.RouterGroup) {
	g := r.Group("/telemetry")
	g.POST("/open", open)
	g.POST("/close", closeTelemetry)
	g.POST("/heartbeat", heartbeat)
}
