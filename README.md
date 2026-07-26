# Satuklik Backend

Backend Satuklik — E-Commerce MVP. Golang (Echo) + PostgreSQL.

## Prasyarat

- Go 1.26.5
- Docker & Docker Compose
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI

## Setup

1. Copy `.env.example` jadi `.env`, sesuaikan kalau perlu:
   ```
   cp .env.example .env
   ```
2. Install dependency:
   ```
   go mod download
   ```

## Menjalankan Lokal (tanpa Docker untuk app)

1. Nyalain database:
   ```
   docker compose up -d db
   ```
2. Jalanin migration:
   ```
   migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/satuklik?sslmode=disable" up
   ```
3. Jalanin server:
   ```
   go run ./cmd/api
   ```
4. Cek: `http://localhost:8080/ping`

## Menjalankan via Docker Compose (app + db)

```
docker compose up --build
```

Migration tetap perlu dijalanin manual (belum diotomatisasi) — jalanin command migrate di atas setelah container nyala.

## Migration

- Naik: `migrate -path migrations -database "<DSN>" up`
- Turun 1 langkah: `migrate -path migrations -database "<DSN>" down 1`
- Bikin migration baru: `migrate create -ext sql -dir migrations -seq <nama_migration>`

## Struktur Folder

```
cmd/api/             entry point aplikasi
internal/
  config/             load & simpan environment variable
  repository/         koneksi & query ke database
  delivery/http/      handler & routing HTTP
  model/              struct domain (belum dipakai, disiapin buat Auth/Product/Order)
  usecase/            business logic (belum dipakai, disiapin buat Auth/Product/Order)
  middlewares/        middleware reusable (role-check dsb, disiapin buat Auth Foundation)
migrations/           schema database (golang-migrate)
```
