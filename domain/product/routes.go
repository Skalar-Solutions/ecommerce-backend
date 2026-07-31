package product

import (
	"github.com/labstack/echo/v4"

	appmiddleware "satuklik-backend/pkg/middleware"
)

func RegisterRoutes(e *echo.Echo, h *Handler, jwtSecret string) {
	// Customer-facing, publik, tanpa login (docs/satuklik-api.yml: security: [])
	e.GET("/products", h.ListPublic)
	e.GET("/products/:product_id", h.GetPublic)

	// Admin, role owner (SKA-68)
	admin := e.Group("/admin/products", appmiddleware.RequireRole(jwtSecret, "owner"))
	admin.GET("", h.ListAdmin)
	admin.POST("", h.Create)
	admin.PUT("/:product_id", h.Update)
	admin.DELETE("/:product_id", h.Delete)
}
