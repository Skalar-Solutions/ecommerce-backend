package repository

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"

	"satuklik-backend/internal/config"
)

// NewPostgresConnection buka koneksi ke Postgres pake DSN dari Config, dan
// mastiin koneksinya beneran hidup lewat Ping sebelum dikembaliin ke caller.
// Kalau gagal connect, caller (main.go) yang mutusin mau fatal atau retry -
// fungsi ini cuma tanggung jawab buka koneksi, bukan nentuin app harus mati.
func NewPostgresConnection(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("failed to open db connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("database not responding: %w", err)
	}

	return db, nil
}