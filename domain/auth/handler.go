package auth

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	service *Service
	secureCookie bool
}

func NewHandler(service *Service, secureCookie bool) *Handler {
	return &Handler{service: service, secureCookie: secureCookie}
}

func (h *Handler) GoogleLogin(c echo.Context) error {
	url := h.service.AuthCodeURL("state")
	return c.Redirect(http.StatusTemporaryRedirect, url)
}

func (h *Handler) GoogleCallback(c echo.Context) error {
	code := c.QueryParam("code")
	if code == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "missing authorization code"})
	}

	u, err := h.service.HandleCallback(c.Request().Context(), code)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"message": "google auth failed"})
	}

	token, err := h.service.IssueToken(u)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "failed to issue session"})
	}

	c.SetCookie(&http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(7 * 24 * time.Hour),
	})

	return c.JSON(http.StatusOK, map[string]interface{}{
		"email": u.Email,
		"role":  u.Role,
	})
}