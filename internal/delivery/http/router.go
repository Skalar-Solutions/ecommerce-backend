package http

import (
	"database/sql"

	"github.com/labstack/echo/v4"
)

// NewRouter daftarin semua route ke instance Echo yang di-passing dari main.go.
// Endpoint Auth/Product/Order di sprint depan bakal nambah di sini juga,
// masing-masing manggil handler yang gantung ke service, bukan langsung ke db.
func NewRouter(e *echo.Echo, db *sql.DB) {
	e.GET("/ping", HealthCheckHandler(db))
}