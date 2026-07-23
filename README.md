# satuklik-db

Database setup untuk Satuklik E-Commerce MVP (PostgreSQL 16, via Docker).
Dibangun berdasarkan PRD v1.2 (Shopping Cart masuk MVP — checkout
multi-produk per order).

## Struktur

```
satuklik-db/
├── docker-compose.yml
├── SCHEMA.md
└── migrations/
    ├── 001_init_users.up.sql        # tabel users + seed akun owner
    ├── 001_init_users.down.sql
    ├── 002_init_products.up.sql     # tabel products + seed produk dummy (opsional)
    ├── 002_init_products.down.sql
    ├── 003_init_orders.up.sql       # tabel orders (level order)
    ├── 003_init_orders.down.sql
    ├── 004_init_order_items.up.sql  # tabel order_items (detail per item)
    └── 004_init_order_items.down.sql
```

## 1. Nyalakan database

```bash
docker compose up -d
docker compose ps   # pastikan statusnya "running"
```

## 2. Setup migration tool (opsional tapi direkomendasikan)

```bash
# butuh Go ter-install dulu
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# jalankan semua migration
migrate -path migrations -database "postgres://satuklik:satuklik_password@localhost:5432/satuklik?sslmode=disable" up

# rollback semua
migrate -path migrations -database "postgres://satuklik:satuklik_password@localhost:5432/satuklik?sslmode=disable" down

# cek versi migration aktif
migrate -path migrations -database "postgres://satuklik:satuklik_password@localhost:5432/satuklik?sslmode=disable" version
```

## 2b. Alternatif tanpa golang-migrate (manual via docker exec)

**Bash / Git Bash / WSL:**
```bash
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/001_init_users.up.sql
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/002_init_products.up.sql
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/003_init_orders.up.sql
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/004_init_order_items.up.sql
```

**PowerShell:**
```powershell
Get-Content migrations/001_init_users.up.sql | docker exec -i satuklik-pg psql -U satuklik -d satuklik
Get-Content migrations/002_init_products.up.sql | docker exec -i satuklik-pg psql -U satuklik -d satuklik
Get-Content migrations/003_init_orders.up.sql | docker exec -i satuklik-pg psql -U satuklik -d satuklik
Get-Content migrations/004_init_order_items.up.sql | docker exec -i satuklik-pg psql -U satuklik -d satuklik
```

Rollback manual (urutan terbalik):
```bash
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/004_init_order_items.down.sql
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/003_init_orders.down.sql
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/002_init_products.down.sql
docker exec -i satuklik-pg psql -U satuklik -d satuklik < migrations/001_init_users.down.sql
```

## 3. Verifikasi

```bash
docker exec -it satuklik-pg psql -U satuklik -d satuklik -c "\dt"
docker exec -it satuklik-pg psql -U satuklik -d satuklik -c "SELECT * FROM users WHERE role = 'owner';"
docker exec -it satuklik-pg psql -U satuklik -d satuklik -c "SELECT * FROM orders WHERE payment_status = 'paid' AND fulfillment_status = 'pending';"
```

## Re-run seed kalau environment di-reset

Seed akun owner ada di `migrations/001_init_users.up.sql`, sudah
**idempotent** (`ON CONFLICT (email) DO NOTHING`) — aman dijalankan ulang
kapan saja.

- **Environment direset total** (volume Docker dihapus): jalankan ulang
  urutan lengkap dari `docker compose up -d`, lalu apply migration
  `001` → `004` seperti langkah 2/2b di atas.
- **Cuma mau pastikan akun owner ada** (tabel sudah ada): re-run saja
  `001_init_users.up.sql` — bagian `CREATE TABLE`/`CREATE TYPE` akan
  error "already exists" (abaikan, ini normal), bagian `INSERT` owner
  akan otomatis di-skip kalau email-nya sudah terdaftar.

## Connection string / credential untuk tim Backend

```
DATABASE_URL=postgres://satuklik:satuklik_password@localhost:5432/satuklik?sslmode=disable
```

| Field | Value |
|---|---|
| Host | localhost |
| Port | 5432 |
| Database | satuklik |
| Username | satuklik |
| Password | satuklik_password |

## Menambah migration baru (Sprint 2+)

Jangan edit file migration yang sudah pernah di-apply. Buat file baru
dengan nomor lanjutan, contoh:

```
migrations/005_add_index_orders_created_at.up.sql
migrations/005_add_index_orders_created_at.down.sql
```
