package auth

import (
	"github.com/labstack/echo/v4"

	appmiddleware "satuklik-backend/pkg/middleware"
)

func RegisterRoutes(e *echo.Echo, h *Handler, jwtSecret string) {
	g := e.Group("/auth/google")
	g.GET("/login", h.GoogleLogin)
	g.GET("/callback", h.GoogleCallback)

	e.GET("/auth/me", h.Me, appmiddleware.RequireRole(jwtSecret, "customer", "owner"))
	e.POST("/auth/logout", h.Logout)
}