package auth

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	service      *Service
	secureCookie bool
	frontendURL  string
}

func NewHandler(service *Service, secureCookie bool, frontendURL string) *Handler {
	return &Handler{service: service, secureCookie: secureCookie, frontendURL: frontendURL}
}

func (h *Handler) GoogleLogin(c echo.Context) error {
	redirect := c.QueryParam("redirect")
	url := h.service.AuthCodeURL(redirect)
	return c.Redirect(http.StatusFound, url)
}

func (h *Handler) GoogleCallback(c echo.Context) error {
	code := c.QueryParam("code")
	state := c.QueryParam("state")

	if code == "" {
		return c.Redirect(http.StatusFound, h.frontendURL+"/?error=oauth_failed")
	}

	u, err := h.service.HandleCallback(c.Request().Context(), code)
	if err != nil {
		return c.Redirect(http.StatusFound, h.frontendURL+"/?error=oauth_failed")
	}

	token, err := h.service.IssueToken(u)
	if err != nil {
		return c.Redirect(http.StatusFound, h.frontendURL+"/?error=oauth_failed")
	}

	c.SetCookie(&http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(7 * 24 * time.Hour),
	})

	return c.Redirect(http.StatusFound, h.frontendURL+resolveRedirect(state, string(u.Role)))
}

func (h *Handler) Me(c echo.Context) error {
	email, _ := c.Get("user_email").(string)
	role, _ := c.Get("user_role").(string)
	return c.JSON(http.StatusOK, map[string]string{"email": email, "role": role})
}

func (h *Handler) Logout(c echo.Context) error {
	c.SetCookie(&http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	return c.NoContent(http.StatusNoContent)
}

// resolveRedirect nentuin path FE tujuan setelah login. Kalau ada `requested`
// (dari state) dan role-nya cocok, honor itu. Kalau nggak ada atau role nggak
// cocok (misal customer minta redirect ke /admin/*), fallback ke default per role.
func resolveRedirect(requested, role string) string {
	if requested != "" {
		if !(strings.HasPrefix(requested, "/admin") && role != "owner") {
			return requested
		}
	}
	if role == "owner" {
		return "/admin/products"
	}
	return "/"
}