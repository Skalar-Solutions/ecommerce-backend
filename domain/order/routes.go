package order

import (
	"github.com/labstack/echo/v4"

	appmiddleware "satuklik-backend/pkg/middleware"
)

func RegisterRoutes(e *echo.Echo, h *Handler, jwtSecret string) {
	g := e.Group("/orders", appmiddleware.RequireRole(jwtSecret, "customer", "owner"))
	g.POST("", h.CreateOrder)
	g.GET("/:order_id", h.GetOrder)

	// Admin, role owner (SKA-69)
	admin := e.Group("/admin/orders", appmiddleware.RequireRole(jwtSecret, "owner"))
	admin.GET("", h.ListAdminOrders)
	admin.PATCH("/:order_id/status", h.UpdateOrderStatus)

	e.POST("/webhooks/xendit", h.HandleXenditWebhook)
}