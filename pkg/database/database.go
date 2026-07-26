// File ini bertanggung jawab buka & verifikasi koneksi ke PostgreSQL.
// Dipanggil sekali saat server start. Kalau koneksi gagal, caller (main.go)
// yang mutusin mau fatal atau retry.
//
// Mengembalikan *sql.DB yang dipakai bareng-bareng sama semua domain
// (core/auth, core/product, core/order) sebagai satu connection pool.

package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"

	"satuklik-backend/config"
)

// Connect buka koneksi ke Postgres pake DSN dari Config, dan mastiin
// koneksinya beneran hidup lewat Ping sebelum dikembaliin ke caller.
func Connect(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("failed to open db connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("database not responding: %w", err)
	}

	return db, nil
}
