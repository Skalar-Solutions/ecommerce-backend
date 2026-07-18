package http

import (
	"database/sql"
	"net/http"

	"github.com/labstack/echo/v4"
)

// HealthCheckHandler ngecek server + koneksi DB masih hidup. Sekarang dipake
// buat verifikasi manual, nanti juga berguna sebagai health check endpoint
// buat infra (load balancer / uptime monitor pas udah di Biznet Gio).
func HealthCheckHandler(db *sql.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		if err := db.Ping(); err != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{
				"message": "database not responding",
			})
		}

		return c.JSON(http.StatusOK, map[string]string{
			"message": "pong! server is running",
		})
	}
}