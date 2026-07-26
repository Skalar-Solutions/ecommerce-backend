package auth

import "github.com/labstack/echo/v4"

func RegisterRoutes(e *echo.Echo, h *Handler) {
	g := e.Group("/auth/google")
	g.GET("/login", h.GoogleLogin)
	g.GET("/callback", h.GoogleCallback)
}