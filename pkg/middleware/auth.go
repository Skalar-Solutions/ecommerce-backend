package middleware

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"satuklik-backend/pkg/token"
)

// RequireRole balikin Echo middleware yang mastiin request punya JWT valid
// di cookie "session_token" DAN role-nya sesuai salah satu dari allowedRoles.
func RequireRole(jwtSecret string, allowedRoles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			cookie, err := c.Cookie("session_token")
			if err != nil || cookie.Value == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"message": "missing session"})
			}

			claims, err := token.Verify(jwtSecret, cookie.Value)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"message": "invalid or expired session"})
			}

			if !roleAllowed(claims.Role, allowedRoles) {
				return c.JSON(http.StatusForbidden, map[string]string{"message": "insufficient role"})
			}

			c.Set("user_id", claims.UserID)
			c.Set("user_email", claims.Email)
			c.Set("user_role", claims.Role)

			return next(c)
		}
	}
}

func roleAllowed(role string, allowed []string) bool {
	for _, r := range allowed {
		if strings.EqualFold(role, r) {
			return true
		}
	}
	return false
}