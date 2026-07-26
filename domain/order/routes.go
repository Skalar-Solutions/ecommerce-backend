package order

import (
	"github.com/labstack/echo/v4"

	appmiddleware "satuklik-backend/pkg/middleware"
)

func RegisterRoutes(e *echo.Echo, h *Handler, jwtSecret string) {
	g := e.Group("/orders", appmiddleware.RequireRole(jwtSecret, "customer", "owner"))
	g.POST("", h.CreateOrder)
	g.GET("/:order_id", h.GetOrder)

	e.POST("/webhooks/xendit", h.HandleXenditWebhook)
}